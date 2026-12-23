package appdata

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/MeguruMacabre/eclyps-pack/internal/fsops"
)

type Role string

const (
	Launcher Role = "launcher"
	Host     Role = "host"
)

func (role Role) names() (folder, legacy, env string, err error) {
	switch role {
	case Launcher:
		return "Launcher", "ECLYPS PACK", "ECLYPS_PACK_DATA_DIR", nil
	case Host:
		return "Host", "ECLYPS HOST", "ECLYPS_HOST_DATA_DIR", nil
	default:
		return "", "", "", fmt.Errorf("unknown application role")
	}
}

func locations(role Role) (current, legacy string, err error) {
	folder, old, _, err := role.names()
	if err != nil {
		return "", "", err
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return "", "", err
	}
	if runtime.GOOS != "windows" {
		p := filepath.Join(config, old)
		return p, p, nil
	}
	local, err := os.UserCacheDir()
	if err != nil {
		return "", "", err
	}
	if role == Launcher {
		config = local
	}
	return filepath.Join(local, "ECLYPS", folder), filepath.Join(config, old), nil
}

func DefaultDirectory(role Role) (string, error) {
	current, _, err := locations(role)
	return current, err
}

func Directory(role Role) (string, error) {
	_, _, env, err := role.names()
	if err != nil {
		return "", err
	}
	if dir := os.Getenv(env); dir != "" {
		return filepath.Abs(dir)
	}
	current, legacy, err := locations(role)
	if err != nil {
		return "", err
	}
	if current != legacy {
		if err := migrate(legacy, current); err != nil {
			return "", fmt.Errorf("миграция данных ECLYPS (%s → %s): %w", legacy, current, err)
		}
	}
	return current, nil
}

func directoryExists(path string) (bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return false, fmt.Errorf("небезопасный путь: %s", path)
	}
	return true, nil
}

func migrate(old, dest string) error {
	oldExists, err := directoryExists(old)
	if err != nil {
		return err
	}
	parent := filepath.Dir(dest)
	if _, err := directoryExists(parent); err != nil {
		return err
	}
	exists, err := directoryExists(dest)
	if err != nil {
		return err
	}
	if !oldExists {
		return nil
	}
	if exists {
		entries, err := os.ReadDir(dest)
		if err != nil {
			return err
		}
		if len(entries) != 0 {
			oldEntries, err := os.ReadDir(old)
			if err != nil {
				return err
			}
			if len(oldEntries) == 0 {
				return os.Remove(old)
			}
			return fmt.Errorf("найдены два непустых каталога; оба сохранены. Объедините их вручную после резервного копирования")
		}
	}
	// Swap recovery in 0.4.1 may reference absolute paths. Refuse to move an
	// interrupted transaction; ordinary committed worlds/instances are moved intact.
	for _, sub := range []string{"instances", "testing"} {
		entries, err := os.ReadDir(filepath.Join(old, sub))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		backups := filepath.Join(old, sub, ".backups")
		backupEntries, err := os.ReadDir(backups)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		for _, entry := range backupEntries {
			if strings.HasSuffix(entry.Name(), ".swap.json") {
				return fmt.Errorf("найден незавершённый журнал замены: %s", filepath.Join(backups, entry.Name()))
			}
			if !entry.IsDir() {
				continue
			}
			children, err := os.ReadDir(filepath.Join(backups, entry.Name()))
			if err != nil {
				return err
			}
			for _, child := range children {
				if strings.HasSuffix(child.Name(), ".swap.json") {
					return fmt.Errorf("найден незавершённый журнал замены: %s", filepath.Join(backups, entry.Name(), child.Name()))
				}
			}
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			if err := fsops.CheckPending(filepath.Join(old, sub, entry.Name())); err != nil {
				return err
			}
		}
	}
	if exists {
		if err := os.Remove(dest); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	return fsops.Rename(old, dest)
}

func legacyProfiles(role Role) ([]string, error) {
	if _, _, _, err := role.names(); err != nil {
		return nil, err
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(base)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	matcher := regexp.MustCompile("^eclyps-" + string(role) + "(-[0-9]+\\.[0-9]+\\.[0-9]+-windows-(amd64|arm64)-setup)?\\.exe$")
	var result []string
	for _, entry := range entries {
		if entry.IsDir() && matcher.MatchString(entry.Name()) {
			result = append(result, filepath.Join(base, entry.Name()))
		}
	}
	return result, nil
}

func removeKnown(path string) error {
	exists, err := directoryExists(path)
	if err != nil || !exists {
		return err
	}
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer root.Close()
	return root.RemoveAll(filepath.Base(path))
}

func overlapsOverride(role Role, path string) bool {
	_, _, env, err := role.names()
	if err != nil || os.Getenv(env) == "" {
		return false
	}
	override, err := filepath.Abs(os.Getenv(env))
	if err != nil {
		return true
	}
	target, err := filepath.Abs(path)
	if err != nil {
		return true
	}
	if runtime.GOOS == "windows" {
		override, target = strings.ToLower(override), strings.ToLower(target)
	}
	for _, pair := range [][2]string{{target, override}, {override, target}} {
		rel, err := filepath.Rel(pair[0], pair[1])
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

func CleanupLegacyProfiles(role Role) error {
	if runtime.GOOS != "windows" {
		return nil
	}
	paths, err := legacyProfiles(role)
	if err != nil {
		return err
	}
	var errs []error
	for _, path := range paths {
		if overlapsOverride(role, path) {
			continue
		}
		errs = append(errs, removeKnown(path))
	}
	return errors.Join(errs...)
}

// Cleanup removes disposable files only; full removal also removes saved data
// from this profile's default directories, never an environment override.
func Cleanup(role Role, full bool) error {
	current, legacy, err := locations(role)
	if err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		return fmt.Errorf("Windows cleanup only")
	}
	if _, err := directoryExists(filepath.Dir(current)); err != nil {
		return err
	}
	var errs []error
	for _, path := range []string{current, legacy} {
		exists, err := directoryExists(path)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if !exists {
			continue
		}
		if full {
			if overlapsOverride(role, path) {
				continue
			}
			errs = append(errs, removeKnown(path))
		} else {
			for _, name := range []string{"webview", "updates"} {
				disposable := filepath.Join(path, name)
				if !overlapsOverride(role, disposable) {
					errs = append(errs, removeKnown(disposable))
				}
			}
		}
	}
	errs = append(errs, CleanupLegacyProfiles(role))
	// Remove only an empty shared parent, preserving the other application.
	_ = os.Remove(filepath.Dir(current))
	return errors.Join(errs...)
}

func DataDirectories(role Role) ([]string, error) {
	current, legacy, err := locations(role)
	if err != nil {
		return nil, err
	}
	if current == legacy {
		return []string{current}, nil
	}
	return []string{current, legacy}, nil
}
