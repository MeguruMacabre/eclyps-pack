package pack

type ModifiedFile struct {
	Previous FileEntry
	Current  FileEntry
}

type Changes struct {
	Added     []FileEntry
	Modified  []ModifiedFile
	Removed   []FileEntry
	Unchanged int
}

func Compare(previous, current Manifest) Changes {
	var changes Changes

	oldFiles := make(map[string]FileEntry, len(previous.Files))
	newFiles := make(map[string]FileEntry, len(current.Files))

	for _, file := range previous.Files {
		oldFiles[file.Path] = file
	}

	for _, file := range current.Files {
		newFiles[file.Path] = file

		old, exists := oldFiles[file.Path]
		if !exists {
			changes.Added = append(changes.Added, file)
			continue
		}

		if old.SHA256 != file.SHA256 || old.Size != file.Size {
			changes.Modified = append(
				changes.Modified,
				ModifiedFile{
					Previous: old,
					Current:  file,
				},
			)
			continue
		}

		changes.Unchanged++
	}

	for _, file := range previous.Files {
		if _, exists := newFiles[file.Path]; !exists {
			changes.Removed = append(changes.Removed, file)
		}
	}

	return changes
}
