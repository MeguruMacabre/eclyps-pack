package selfupdate

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSignedUpdate(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	ext := map[string]string{"windows": ".exe", "darwin": ".pkg", "linux": ".deb"}[runtime.GOOS]
	file := filepath.Join(root, "fixture"+ext)
	if err := os.WriteFile(file, []byte("test installer bytes (never executed)"), 0600); err != nil {
		t.Fatal(err)
	}
	p := runtime.GOOS + "-" + runtime.GOARCH
	release, err := ManifestForFile("launcher", p, "1.0.1", file, key)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "launcher", p)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, release.Filename), data, 0600); err != nil {
		t.Fatal(err)
	}
	save := func(v Manifest) {
		t.Helper()
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, "latest.json"), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	save(release)
	srv := httptest.NewServer(http.FileServer(http.Dir(root)))
	defer srv.Close()
	m, err := New(srv.URL, base64.StdEncoding.EncodeToString(pub), "launcher", "1.0.0", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	v, err := m.Check(context.Background())
	if err != nil || v == nil || v.Version != "1.0.1" {
		t.Fatalf("%+v %v", v, err)
	}
	path, err := m.Download(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := m.Start(context.Background(), path); err == nil {
		t.Fatal("corrupted installer would be executed")
	}
	invalid := release
	invalid.Version = "1.0.2"
	save(invalid)
	if _, err := m.Check(context.Background()); err == nil {
		t.Fatal("invalid signature accepted")
	}
}
