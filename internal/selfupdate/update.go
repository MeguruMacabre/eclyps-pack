package selfupdate

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"golang.org/x/mod/semver"
)

type Manifest struct {
	App       string `json:"app"`
	Platform  string `json:"platform"`
	Version   string `json:"version"`
	Filename  string `json:"filename"`
	Size      int64  `json:"size"`
	SHA256    string `json:"sha256"`
	Signature string `json:"signature"`
}

func (m Manifest) SigningBytes() []byte { m.Signature = ""; data, _ := json.Marshal(m); return data }
func ManifestForFile(app, platform, version, path string, key ed25519.PrivateKey) (Manifest, error) {
	f, err := os.Open(path)
	if err != nil {
		return Manifest{}, err
	}
	defer f.Close()
	h := sha256.New()
	size, err := io.Copy(h, f)
	if err != nil {
		return Manifest{}, err
	}
	m := Manifest{App: app, Platform: platform, Version: version, Filename: filepath.Base(path), Size: size, SHA256: hex.EncodeToString(h.Sum(nil))}
	m.Signature = base64.StdEncoding.EncodeToString(ed25519.Sign(key, m.SigningBytes()))
	return m, nil
}

type Manager struct {
	Base      string
	LocalBase string
	Key       ed25519.PublicKey
	App       string
	Version   string
	Dir       string
}

func New(base, pub, app, version, dir string, local ...string) (*Manager, error) {
	if base == "" || pub == "" {
		return nil, nil
	}
	key, err := base64.StdEncoding.DecodeString(pub)
	u, e := url.Parse(base)
	if err != nil || len(key) != ed25519.PublicKeySize || e != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("invalid update configuration")
	}
	m := &Manager{Base: strings.TrimRight(base, "/"), Key: key, App: app, Version: version, Dir: dir}
	if len(local) > 0 && local[0] != "" {
		u, err := url.Parse(local[0])
		if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return nil, fmt.Errorf("invalid local update configuration")
		}
		m.LocalBase = strings.TrimRight(local[0], "/")
	}
	return m, nil
}
func (m *Manager) base(base string) string {
	return base + "/" + m.App + "/" + runtime.GOOS + "-" + runtime.GOARCH
}
func (m *Manager) Check(ctx context.Context) (*Manifest, error) {
	v, _, err := m.checkSource(ctx)
	return v, err
}
func (m *Manager) checkSource(ctx context.Context) (*Manifest, string, error) {
	if m.LocalBase != "" && m.LocalBase != m.Base {
		// Probe only transport availability, never fall back after invalid signatures.
		localCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		req, err := http.NewRequestWithContext(localCtx, http.MethodGet, m.base(m.LocalBase)+"/latest.json", nil)
		if err == nil {
			cl := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
			resp, e := cl.Do(req)
			if e == nil {
				resp.Body.Close()
				cancel()
				if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusNotFound {
					v, e := m.checkAt(ctx, m.LocalBase)
					return v, m.LocalBase, e
				}
			}
		}
		cancel()
	}
	v, err := m.checkAt(ctx, m.Base)
	return v, m.Base, err
}
func (m *Manager) checkAt(ctx context.Context, base string) (*Manifest, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.base(base)+"/latest.json", nil)
	if err != nil {
		return nil, err
	}
	cl := http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := cl.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return nil, nil
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("update server HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 65537))
	if err != nil || len(data) > 65536 {
		return nil, fmt.Errorf("invalid update manifest")
	}
	var v Manifest
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	sig, err := base64.StdEncoding.DecodeString(v.Signature)
	if err != nil || !ed25519.Verify(m.Key, v.SigningBytes(), sig) {
		return nil, fmt.Errorf("invalid release signature")
	}
	if v.App != m.App || v.Platform != runtime.GOOS+"-"+runtime.GOARCH || !semver.IsValid("v"+v.Version) || !semver.IsValid("v"+m.Version) {
		return nil, fmt.Errorf("invalid release metadata")
	}
	if semver.Compare("v"+v.Version, "v"+m.Version) <= 0 {
		return nil, nil
	}
	ext := map[string]string{"windows": ".exe", "darwin": ".pkg", "linux": ".deb"}[runtime.GOOS]
	if ext == "" || v.Filename != filepath.Base(v.Filename) || strings.ContainsAny(v.Filename, "/\\?#%") || !strings.HasSuffix(v.Filename, ext) || v.Size <= 0 || v.Size > 1024*1024*1024 {
		return nil, fmt.Errorf("invalid release installer")
	}
	hash, err := hex.DecodeString(v.SHA256)
	if err != nil || len(hash) != 32 {
		return nil, fmt.Errorf("invalid release checksum")
	}
	return &v, nil
}
func (m *Manager) Download(ctx context.Context, report func(download.Progress)) (string, error) {
	v, base, err := m.checkSource(ctx)
	if err != nil {
		return "", err
	}
	if v == nil {
		return "", fmt.Errorf("no update available")
	}
	if err := os.MkdirAll(m.Dir, 0700); err != nil {
		return "", err
	}
	path := filepath.Join(m.Dir, v.Filename)
	if err := download.Download(ctx, download.Request{URL: m.base(base) + "/" + url.PathEscape(v.Filename), Path: path, SHA256: v.SHA256, Size: v.Size}, report); err != nil {
		return "", err
	}
	return path, nil
}
func (m *Manager) Start(ctx context.Context, path string) error {
	// Reverify the exact on-disk installer immediately before execution.
	v, err := m.Check(ctx)
	if err != nil {
		return err
	}
	if v == nil || filepath.Base(path) != v.Filename {
		return fmt.Errorf("release changed; download again")
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(h, f)
	f.Close()
	if err != nil || n != v.Size || hex.EncodeToString(h.Sum(nil)) != v.SHA256 {
		return fmt.Errorf("installer checksum mismatch")
	}
	return openInstaller(path)
}
