package java

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

type Info struct {
	Version        string
	RuntimeVersion string
	Vendor         string
	Architecture   string
	Home           string
}

func Inspect(ctx context.Context, executable string) (Info, error) {
	cmd := exec.CommandContext(ctx, executable,
		"-XshowSettings:properties",
		"-version",
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return Info{}, fmt.Errorf("inspect java: %w", err)
	}

	return parseInfo(string(out))
}

func parseInfo(out string) (Info, error) {
	var info Info

	for line := range strings.SplitSeq(out, "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		switch key {
		case "java.version":
			info.Version = value
		case "java.vendor":
			info.Vendor = value
		case "os.arch":
			info.Architecture = value
		case "java.home":
			info.Home = value
		case "java.runtime.version":
			info.RuntimeVersion = value
		}

	}

	if info.Version == "" || info.Vendor == "" ||
		info.Architecture == "" || info.RuntimeVersion == "" || info.Home == "" {
		return Info{}, fmt.Errorf(
			"incomplete java information: %+v",
			info,
		)
	}

	return info, nil
}
