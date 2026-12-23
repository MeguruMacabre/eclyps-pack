package pack

import (
	"encoding/hex"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

func (m Manifest) Validate() error {
	metadata := m.Metadata
	if metadata.Platform != "" && !ValidPlatform(metadata.Platform) {
		return fmt.Errorf("invalid platform")
	}
	if m.Runtime != nil {
		if err := m.Runtime.Validate(metadata); err != nil {
			return err
		}
	}
	if err := validateArtwork(metadata.Icon, "icon.png"); err != nil {
		return err
	}
	if err := validateArtwork(metadata.Cover, "cover.png"); err != nil {
		return err
	}

	if !idPattern.MatchString(metadata.ID) ||
		reservedIDPattern.MatchString(metadata.ID) {
		return fmt.Errorf("invalid pack id: %q", metadata.ID)
	}

	if strings.TrimSpace(metadata.Name) == "" {
		return fmt.Errorf("pack name is required")
	}

	if !validComponent(metadata.Version) {
		return fmt.Errorf("invalid pack version")
	}

	if !validComponent(metadata.MinecraftVersion) {
		return fmt.Errorf("invalid minecraft version")
	}

	switch metadata.Loader {
	case "vanilla":
	case "neoforge":
		if !validComponent(metadata.LoaderVersion) {
			return fmt.Errorf("invalid neoforge version")
		}
	default:
		return fmt.Errorf("unsupported loader: %s", metadata.Loader)
	}

	if metadata.JavaMajor <= 0 {
		return fmt.Errorf("invalid java version")
	}

	if !validComponent(metadata.ProfileID) {
		return fmt.Errorf("invalid profile id")
	}

	for _, dir := range metadata.UpdateDirs {
		if !validComponent(dir) || shouldExclude(dir) {
			return fmt.Errorf("invalid update directory: %q", dir)
		}
	}

	seen := make(map[string]struct{}, len(m.Files))

	for _, file := range m.Files {
		if !validFilePath(file.Path) || shouldExclude(file.Path) {
			return fmt.Errorf("invalid file path: %q", file.Path)
		}

		if file.Size < 0 {
			return fmt.Errorf("invalid file size: %s", file.Path)
		}

		if !validSHA256(file.SHA256) {
			return fmt.Errorf("invalid checksum: %s", file.Path)
		}

		key := strings.ToLower(file.Path)

		if _, exists := seen[key]; exists {
			return fmt.Errorf("duplicate file: %s", file.Path)
		}

		seen[key] = struct{}{}
	}

	for name := range seen {
		for parent := path.Dir(name); parent != "."; parent = path.Dir(parent) {
			if _, exists := seen[parent]; exists {
				return fmt.Errorf("file and directory conflict: %s", parent)
			}
		}
	}

	return nil
}

func validSHA256(value string) bool {
	if len(value) != 64 || value != strings.ToLower(value) {
		return false
	}

	_, err := hex.DecodeString(value)
	return err == nil
}

func validFilePath(value string) bool {
	if value == "." || !fs.ValidPath(value) {
		return false
	}

	for _, component := range strings.Split(value, "/") {
		if !validComponent(component) {
			return false
		}
	}

	return true
}

func validComponent(value string) bool {
	if value == "." || !fs.ValidPath(value) {
		return false
	}

	if strings.ContainsAny(value, `\/:*?"<>|`) {
		return false
	}

	if strings.HasSuffix(value, ".") ||
		strings.HasSuffix(value, " ") {
		return false
	}

	for _, r := range value {
		if r < 32 {
			return false
		}
	}

	name, _, _ := strings.Cut(value, ".")

	return !reservedIDPattern.MatchString(strings.ToLower(name))
}

func ValidID(id string) bool {
	return idPattern.MatchString(id) &&
		!reservedIDPattern.MatchString(id)
}

func ValidVersion(version string) bool {
	return validComponent(version)
}
