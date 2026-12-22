package java

import (
	"fmt"
	"runtime"
)

func platform() (string, string, error) {
	var os string
	var arch string

	switch runtime.GOOS {
	case "windows", "linux":
		os = runtime.GOOS
	case "darwin":
		os = "mac"
	default:
		return "", "", fmt.Errorf(
			"unsupported OS: %s", runtime.GOOS,
		)
	}

	switch runtime.GOARCH {
	case "amd64":
		arch = "x64"
	case "arm64":
		arch = "aarch64"
	default:
		return "", "", fmt.Errorf(
			"unsupported architecture: %s", runtime.GOARCH,
		)
	}

	return os, arch, nil
}
