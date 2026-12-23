package pack

import "path/filepath"

type Instance struct {
	Dir      string
	Metadata Metadata
}

func (i Instance) GameDir() string {
	return filepath.Join(i.Dir, "game")
}

func (i Instance) PackDir() string {
	return filepath.Join(i.Dir, "pack")
}

func (i Instance) MetadataPath() string {
	return filepath.Join(i.Dir, "pack.json")
}
