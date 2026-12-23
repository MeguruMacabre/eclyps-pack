package pack

func LoadManifest(path string) (Manifest, error) {
	var manifest Manifest

	if err := readJSON(path, &manifest); err != nil {
		return Manifest{}, err
	}

	return manifest, nil
}

func SaveManifest(path string, manifest Manifest) error {
	return saveJSON(path, manifest)
}
