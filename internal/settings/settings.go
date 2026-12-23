package settings

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var usernamePattern = regexp.MustCompile(
	`^[a-zA-Z0-9_]{3,16}$`,
)

type Settings struct {
	Username           string           `json:"username"`
	RAMGiB             int              `json:"ram_gib"`
	GC                 GarbageCollector `json:"gc"`
	JVMArgs            []string         `json:"jvm_args"`
	RepositoryURL      string           `json:"repository_url"`
	LocalRepositoryURL string           `json:"local_repository_url"`
}

func Defaults(
	totalMemory uint64,
	_ string,
	_ string,
) Settings {
	return Settings{
		RAMGiB:  DefaultRAM(totalMemory),
		GC:      G1GC,
		JVMArgs: []string{},
	}
}

func (s Settings) Validate() error {
	if s.Username != "" &&
		!usernamePattern.MatchString(s.Username) {
		return fmt.Errorf("invalid username")
	}

	if s.RAMGiB <= 0 {
		return fmt.Errorf("invalid RAM allocation")
	}

	if s.RepositoryURL != "" {
		if err := validateURL(s.RepositoryURL); err != nil {
			return fmt.Errorf("repository URL: %w", err)
		}
	}
	if _, err := s.GC.JVMArgs(); err != nil {
		return err
	}

	if s.LocalRepositoryURL != "" {
		if err := validateURL(s.LocalRepositoryURL); err != nil {
			return fmt.Errorf("local repository URL: %w", err)
		}
	}

	for _, arg := range s.JVMArgs {
		if strings.TrimSpace(arg) == "" {
			return fmt.Errorf("empty JVM argument")
		}

		if strings.HasPrefix(arg, "-Xmx") ||
			strings.HasPrefix(arg, "-Xms") || strings.HasPrefix(arg, "-XX:MaxRAM") || strings.HasPrefix(arg, "-XX:InitialRAM") {
			return fmt.Errorf(
				"memory must be configured separately: %s",
				arg,
			)
		}
		if strings.HasPrefix(arg, "-XX:") && (strings.Contains(arg, "Use") && strings.HasSuffix(arg, "GC") || strings.Contains(arg, "ZGenerational")) {
			return fmt.Errorf("garbage collector must be configured separately: %s", arg)
		}
	}

	return nil
}

func validateURL(value string) error {
	parsed, err := url.Parse(value)
	if err != nil {
		return err
	}

	if parsed.Scheme != "http" &&
		parsed.Scheme != "https" {
		return fmt.Errorf("unsupported URL scheme")
	}

	if parsed.Hostname() == "" {
		return fmt.Errorf("missing hostname")
	}

	if parsed.User != nil ||
		parsed.RawQuery != "" ||
		parsed.Fragment != "" {
		return fmt.Errorf("invalid repository address")
	}

	return nil
}

func Load(path string, defaults Settings) (Settings, error) {
	data, err := os.ReadFile(path)

	if errors.Is(err, os.ErrNotExist) {
		if err := Save(path, defaults); err != nil {
			return Settings{}, err
		}

		return defaults, nil
	}

	if err != nil {
		return Settings{}, err
	}

	settings := defaults
	settings.GC = ""

	if err := json.Unmarshal(data, &settings); err != nil {
		return Settings{}, err
	}

	if settings.GC == "" {
		settings.GC = G1GC
		legacyDefault := slices.Equal(settings.JVMArgs, []string{"-XX:+UseZGC", "-XX:+ZGenerational"})
		args := make([]string, 0, len(settings.JVMArgs))
		for _, arg := range settings.JVMArgs {
			switch arg {
			case "-XX:+UseZGC":
				if !legacyDefault {
					settings.GC = ZGC
				}
			case "-XX:+UseG1GC":
				settings.GC = G1GC
			case "-XX:+ZGenerational", "-XX:-ZGenerational":
			default:
				args = append(args, arg)
			}
		}
		settings.JVMArgs = args
		if err := Save(path, settings); err != nil {
			return Settings{}, err
		}
	}
	if err := settings.Validate(); err != nil {
		return Settings{}, err
	}

	return settings, nil
}

func Save(path string, settings Settings) error {
	if err := settings.Validate(); err != nil {
		return err
	}

	data, err := json.Marshal(
		settings,
		jsontext.WithIndent("  "),
	)
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	file, err := os.CreateTemp(dir, ".settings-*")
	if err != nil {
		return err
	}

	defer os.Remove(file.Name())
	defer file.Close()

	if _, err := file.Write(data); err != nil {
		return err
	}

	if err := file.Sync(); err != nil {
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(file.Name(), path)
}

func (s *Settings) ResetRepository(defaults Settings) {
	s.RepositoryURL = defaults.RepositoryURL
	s.LocalRepositoryURL = defaults.LocalRepositoryURL
}
