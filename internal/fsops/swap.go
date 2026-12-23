package fsops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// Replace preserves the original tree as backup. A locked directory on
// Windows can still be replaced file by file, with a durable recovery plan.
// The caller must retain stage and backup when preserve is true.
const markerName = ".eclyps-swap-in-progress"

func CheckPending(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, markerName))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("незавершённая замена сборки; не изменяйте файлы вручную до восстановления. Журнал: %s", string(data))
}

func Replace(ctx context.Context, original, staged, backup string) (preserve bool, err error) {
	for _, path := range []string{original, staged} {
		info, e := os.Lstat(path)
		if e != nil {
			return false, e
		}
		if !info.IsDir() {
			return false, fmt.Errorf("not a directory: %s", path)
		}
	}
	if err := CheckPending(original); err != nil {
		return true, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if _, err := os.Lstat(backup); !errors.Is(err, os.ErrNotExist) {
		return false, fmt.Errorf("backup destination unavailable: %s", backup)
	}
	if err := Rename(original, backup); err == nil {
		if err := Rename(staged, original); err != nil {
			if rollback := Rename(backup, original); rollback != nil {
				return true, fmt.Errorf("замена прервана; резервная копия: %s: %w", backup, errors.Join(err, rollback))
			}
			return false, err
		}
		return false, nil
	} else if runtime.GOOS != "windows" {
		return false, err
	}
	return replaceFiles(ctx, original, staged, backup)
}

func Rename(source, target string) error {
	var err error
	for n := 0; n < 6; n++ {
		err = os.Rename(source, target)
		if err == nil || runtime.GOOS != "windows" || !retryableRename(err) {
			return err
		}
		time.Sleep(time.Duration(n+1) * 70 * time.Millisecond)
	}
	return err
}

type tree struct {
	Files []string
	Dirs  []string
}

func scan(root string) (tree, error) {
	var t tree
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			t.Dirs = append(t.Dirs, rel)
		} else if d.Type().IsRegular() {
			t.Files = append(t.Files, rel)
		} else {
			return fmt.Errorf("unsupported file during replacement: %s", path)
		}
		return nil
	})
	return t, err
}

type plan struct {
	Original, Staged, Backup string
	Old, New                 tree
}

func replaceFiles(ctx context.Context, original, staged, backup string) (bool, error) {
	old, err := scan(original)
	if err != nil {
		return false, err
	}
	next, err := scan(staged)
	if err != nil {
		return false, err
	}
	for _, rel := range next.Files {
		if info, err := os.Lstat(filepath.Join(original, rel)); err == nil && info.IsDir() {
			return false, fmt.Errorf("file/directory conflict: %s", rel)
		}
	}
	for _, rel := range next.Dirs {
		if info, err := os.Lstat(filepath.Join(original, rel)); err == nil && !info.IsDir() {
			return false, fmt.Errorf("file/directory conflict: %s", rel)
		}
	}
	if err := os.Mkdir(backup, 0700); err != nil {
		return false, err
	}
	// Store the entire move plan outside the trees so recovery is possible even
	// after a process interruption. No existing files are overwritten.
	journal := backup + ".swap.json"
	data, err := json.Marshal(plan{original, staged, backup, old, next})
	if err != nil {
		return false, err
	}
	f, err := os.OpenFile(journal, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return false, err
	}
	_, err = f.Write(data)
	syncErr := f.Sync()
	closeErr := f.Close()
	if err = errors.Join(err, syncErr, closeErr); err != nil {
		return true, err
	}
	marker := filepath.Join(original, markerName)
	if err := os.WriteFile(marker, []byte(journal), 0600); err != nil {
		_ = os.Remove(journal)
		_ = os.RemoveAll(backup)
		return false, err
	}
	type move struct{ from, to string }
	var moves []move
	rollback := func(cause error) (bool, error) {
		var errs []error
		for i := len(moves) - 1; i >= 0; i-- {
			m := moves[i]
			if err := os.MkdirAll(filepath.Dir(m.from), 0755); err != nil {
				errs = append(errs, err)
				continue
			}
			if _, err := os.Lstat(m.from); !errors.Is(err, os.ErrNotExist) {
				errs = append(errs, fmt.Errorf("rollback destination exists: %s", m.from))
				continue
			}
			if err := Rename(m.to, m.from); err != nil {
				errs = append(errs, err)
			}
		}
		if len(errs) > 0 {
			return true, fmt.Errorf("не удалось завершить откат; сохранены staging и резервная копия %s, журнал %s: %w", backup, journal, errors.Join(append([]error{cause}, errs...)...))
		}
		if err := os.Remove(marker); err != nil {
			return true, fmt.Errorf("откат завершён, но не удалён маркер %s: %w", marker, err)
		}
		_ = os.Remove(journal)
		_ = os.RemoveAll(backup)
		return false, fmt.Errorf("не удалось заменить сборку. Закройте Minecraft и программы, использующие папку сборки; исходные файлы сохранены: %w", cause)
	}
	transfer := func(from, to string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(to), 0755); err != nil {
			return err
		}
		if _, err := os.Lstat(to); !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("destination unavailable: %s", to)
		}
		if err := Rename(from, to); err != nil {
			return err
		}
		moves = append(moves, move{from, to})
		return nil
	}
	for _, rel := range old.Dirs {
		if err := os.MkdirAll(filepath.Join(backup, rel), 0755); err != nil {
			return rollback(err)
		}
	}
	for _, rel := range old.Files {
		if err := transfer(filepath.Join(original, rel), filepath.Join(backup, rel)); err != nil {
			return rollback(err)
		}
	}
	for _, rel := range next.Dirs {
		if err := os.MkdirAll(filepath.Join(original, rel), 0755); err != nil {
			return rollback(err)
		}
	}
	for _, rel := range next.Files {
		if err := transfer(filepath.Join(staged, rel), filepath.Join(original, rel)); err != nil {
			return rollback(err)
		}
	}
	// Remove obsolete empty folders, never delete an unexpected user file.
	for i := len(old.Dirs) - 1; i >= 0; i-- {
		rel := old.Dirs[i]
		if _, err := os.Stat(filepath.Join(staged, rel)); errors.Is(err, os.ErrNotExist) {
			_ = os.Remove(filepath.Join(original, rel))
		}
	}
	if err := os.Remove(marker); err != nil {
		return true, fmt.Errorf("замена завершена, но не удалён маркер %s: %w", marker, err)
	}
	if err := os.Remove(journal); err != nil {
		return true, fmt.Errorf("файлы заменены, но не удалён журнал %s: %w", journal, err)
	}
	return false, nil
}
