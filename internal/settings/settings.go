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
	"strings"
)

var usernamePattern = regexp.MustCompile(
	`^[a-zA-Z0-9_]{3,16}$`,
)

type Settings struct {
	Username           string   `json:"username"`
	RAMGiB             int      `json:"ram_gib"`
	JVMArgs            []string `json:"jvm_args"`
	RepositoryURL      string   `json:"repository_url"`
	LocalRepositoryURL string   `json:"local_repository_url"`
}

func Defaults(
	totalMemory uint64,
	repositoryURL string,
	localRepositoryURL string,
) Settings {
	return Settings{
		RAMGiB: DefaultRAM(totalMemory),
		JVMArgs: []string{
			"-XX:+UseZGC",
			"-XX:+ZGenerational",
		},
		RepositoryURL:      repositoryURL,
		LocalRepositoryURL: localRepositoryURL,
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

	if err := validateURL(s.RepositoryURL); err != nil {
		return fmt.Errorf("repository URL: %w", err)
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
			strings.HasPrefix(arg, "-Xms") {
			return fmt.Errorf(
				"memory must be configured separately: %s",
				arg,
			)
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

	if err := json.Unmarshal(data, &settings); err != nil {
		return Settings{}, err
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
