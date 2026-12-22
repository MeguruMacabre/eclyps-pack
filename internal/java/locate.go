package java

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"runtime"
)

func locateExecutable(ctx context.Context, directory string) (string, error) {
	directory, err := filepath.Abs(directory)
	if err != nil {
		return "", err
	}

	executable := "java"
	if runtime.GOOS == "windows" {
		executable = "java.exe"
	}

	var result string

	err = filepath.WalkDir(directory, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if err := ctx.Err(); err != nil {
			return err
		}

		if entry.Type().IsRegular() &&
			entry.Name() == executable &&
			filepath.Base(filepath.Dir(path)) == "bin" {
			result = path
			return fs.SkipAll
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	if result == "" {
		return "", fmt.Errorf("java executable not found")
	}

	return result, nil
}

func inspectRuntime(
	ctx context.Context,
	directory string,
	major int,
) (Installation, error) {
	executable, err := locateExecutable(ctx, directory)
	if err != nil {
		return Installation{}, err
	}

	info, err := Inspect(ctx, executable)
	if err != nil {
		return Installation{}, err
	}

	compatible, err := info.IsCompatible(major)
	if err != nil {
		return Installation{}, err
	}

	if !compatible {
		return Installation{}, fmt.Errorf("incompatible java version: %s", info.Version)
	}

	return Installation{
		Executable: executable,
		Info:       info,
	}, nil
}
