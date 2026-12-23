package pack

import "strings"

func PlanUpdate(installed, published Manifest) Changes {
	dirs := make(map[string]struct{}, len(published.Metadata.UpdateDirs))

	for _, dir := range published.Metadata.UpdateDirs {
		dirs[dir] = struct{}{}
	}

	previous := filterUpdateFiles(installed, dirs)
	current := filterUpdateFiles(published, dirs)

	return Compare(previous, current)
}

func filterUpdateFiles(
	manifest Manifest,
	dirs map[string]struct{},
) Manifest {
	filtered := Manifest{
		Metadata: manifest.Metadata,
		Files:    make([]FileEntry, 0),
	}

	for _, file := range manifest.Files {
		top, _, found := strings.Cut(file.Path, "/")
		if !found {
			continue
		}

		if _, exists := dirs[top]; exists {
			filtered.Files = append(filtered.Files, file)
		}
	}

	return filtered
}
