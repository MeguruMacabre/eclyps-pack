package launcher

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRecoverInterruptedGameUpdate(t *testing.T) {
	dir := t.TempDir()
	stage := filepath.Join(".updates", "1.0.1")
	file := "versions/fixture/fixture.json"
	write := func(name, text string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("game/"+file, "old runtime")
	write(filepath.ToSlash(filepath.Join(stage, "game", file)), "new runtime")
	for _, name := range []string{"pack.json", "manifest.json"} {
		write(name, "old")
		write(filepath.ToSlash(filepath.Join(stage, name)), "new")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	moves := []updateMove{{target: filepath.Join("game", file), source: filepath.Join(stage, "game", file), backup: filepath.Join(stage, "backup", "game", file), replace: true}}
	for _, name := range []string{"pack.json", "manifest.json"} {
		moves = append(moves, updateMove{target: name, source: filepath.Join(stage, name), backup: filepath.Join(stage, "backup", name), replace: true})
	}
	if err := writeUpdateJournal(root, dir, "1.0.1", moves); err != nil {
		t.Fatal(err)
	}
	if err := moves[0].apply(root); err != nil {
		t.Fatal(err)
	}
	root.Close()
	recovered, err := RecoverUpdate(dir)
	if err != nil || !recovered {
		t.Fatalf("recovery: %v %v", recovered, err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "game", file))
	if err != nil || string(data) != "old runtime" {
		t.Fatalf("runtime: %q %v", data, err)
	}
	recovered, err = RecoverUpdate(dir)
	if err != nil || recovered {
		t.Fatalf("second recovery: %v %v", recovered, err)
	}
}
