package java

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

type Installation struct {
	Executable string
	Info       Info
}

func Discover(ctx context.Context) ([]Installation, error) {
	var candidates []string

	executable := "java"
	if runtime.GOOS == "windows" {
		executable = "java.exe"
	}

	if home := os.Getenv("JAVA_HOME"); home != "" {
		candidates = append(
			candidates,
			filepath.Join(home, "bin", executable),
		)
	}

	if path, err := exec.LookPath(executable); err == nil {
		candidates = append(candidates, path)
	}

	var installations []Installation
	seen := make(map[string]bool)

	for _, path := range candidates {
		path = filepath.Clean(path)

		if seen[path] {
			continue
		}

		seen[path] = true

		info, err := Inspect(ctx, path)

		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		if err != nil {
			continue
		}

		installations = append(installations, Installation{
			Executable: path,
			Info:       info,
		})
	}

	return installations, nil
}
