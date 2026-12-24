package pack

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type JavaArtifact struct {
	Version string    `json:"version"`
	File    FileEntry `json:"file"`
}
type RuntimeManifest struct {
	Files []FileEntry  `json:"files"`
	Java  JavaArtifact `json:"java"`
}

func Platform() string { return runtime.GOOS + "-" + runtime.GOARCH }
func ValidPlatform(p string) bool {
	for _, os := range []string{"windows", "darwin", "linux"} {
		for _, arch := range []string{"amd64", "arm64"} {
			if p == os+"-"+arch {
				return true
			}
		}
	}
	return false
}
func (m RuntimeManifest) Validate(meta Metadata) error {
	if !ValidPlatform(meta.Platform) {
		return fmt.Errorf("runtime requires a platform")
	}
	if len(m.Files) == 0 {
		return fmt.Errorf("empty game runtime")
	}
	j := m.Java
	if j.Version == "" || !validComponent(j.File.Path) || !(strings.HasSuffix(j.File.Path, ".zip") || strings.HasSuffix(j.File.Path, ".tar.gz")) || j.File.Size <= 0 || !validSHA256(j.File.SHA256) {
		return fmt.Errorf("invalid Java archive")
	}
	seen := map[string]bool{}
	profile := "versions/" + meta.ProfileID + "/" + meta.ProfileID + ".json"
	for _, f := range m.Files {
		if !validFilePath(f.Path) || !gamePath(f.Path) || f.Size < 0 || !validSHA256(f.SHA256) {
			return fmt.Errorf("invalid game file %q", f.Path)
		}
		key := strings.ToLower(f.Path)
		if seen[key] {
			return fmt.Errorf("duplicate game file %q", f.Path)
		}
		seen[key] = true
	}
	for key := range seen {
		for parent := filepath.ToSlash(filepath.Dir(key)); parent != "."; parent = filepath.ToSlash(filepath.Dir(parent)) {
			if seen[parent] {
				return fmt.Errorf("conflicting game file %q", parent)
			}
		}
	}
	if !seen[strings.ToLower(profile)] {
		return fmt.Errorf("game profile does not exist: %s", profile)
	}
	return nil
}
func gamePath(path string) bool {
	top, _, ok := strings.Cut(path, "/")
	return ok && (top == "assets" || top == "libraries" || top == "versions") && !strings.HasSuffix(path, "/.incomplete")
}
func ScanGame(ctx context.Context, instance Instance) ([]FileEntry, error) {
	files := []FileEntry{}
	root := instance.GameDir()
	err := filepath.WalkDir(root, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if name == root {
			return nil
		}
		rel, err := filepath.Rel(root, name)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		top, _, _ := strings.Cut(rel, "/")
		if top != "assets" && top != "libraries" && top != "versions" {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() || !gamePath(rel) {
			return fmt.Errorf("unsupported or incomplete game file: %s", rel)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		hash, size, err := hashFile(name)
		if err != nil {
			return err
		}
		files = append(files, FileEntry{Path: rel, Size: size, SHA256: hash, Executable: info.Mode()&0111 != 0})
		return nil
	})
	return files, err
}
func (i Instance) RuntimeDir() string { return filepath.Join(i.Dir, ".runtime") }
func SaveRuntime(i Instance, r RuntimeManifest) error {
	if err := r.Validate(i.Metadata); err != nil {
		return err
	}
	if err := os.MkdirAll(i.RuntimeDir(), 0755); err != nil {
		return err
	}
	return saveJSON(filepath.Join(i.RuntimeDir(), "runtime.json"), r)
}
func LoadRuntime(i Instance) (RuntimeManifest, error) {
	var r RuntimeManifest
	if err := readJSON(filepath.Join(i.RuntimeDir(), "runtime.json"), &r); err != nil {
		return r, err
	}
	return r, r.Validate(i.Metadata)
}
func ScanRelease(ctx context.Context, i Instance) (Manifest, error) {
	m, err := Scan(ctx, i)
	if err != nil {
		return m, err
	}
	r, err := LoadRuntime(i)
	if err != nil {
		return m, fmt.Errorf("prepare runtime on Host first: %w", err)
	}
	files, err := ScanGame(ctx, i)
	if err != nil {
		return m, err
	}
	if i.Metadata.Platform != Platform() {
		// Imported runtimes may be edited on another platform, but never rebuilt
		// there: e.g. Windows cannot faithfully rescan Unix execute bits.
		original := map[string]FileEntry{}
		for _, f := range r.Files {
			original[f.Path] = f
		}
		if len(files) != len(original) {
			return m, fmt.Errorf("game runtime differs on a foreign platform")
		}
		for _, f := range files {
			old, ok := original[f.Path]
			if !ok || old.Size != f.Size || old.SHA256 != f.SHA256 {
				return m, fmt.Errorf("game runtime differs: %s", f.Path)
			}
		}
	} else {
		r.Files = files
	}
	checksum, size, err := hashFile(filepath.Join(i.RuntimeDir(), r.Java.File.Path))
	if err != nil {
		return m, err
	}
	if checksum != r.Java.File.SHA256 || size != r.Java.File.Size {
		return m, fmt.Errorf("Java archive changed")
	}
	m.Runtime = &r
	return m, m.Validate()
}
func (m Manifest) AllFiles() []FileEntry {
	out := append([]FileEntry{}, m.Files...)
	if m.Runtime != nil {
		out = append(out, m.Runtime.Files...)
		out = append(out, m.Runtime.Java.File)
	}
	return append(out, m.Metadata.Artwork()...)
}
