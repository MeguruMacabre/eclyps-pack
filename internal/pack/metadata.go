package pack

type Metadata struct {
	Platform         string     `json:"platform,omitempty"`
	ID               string     `json:"id"`
	Name             string     `json:"name"`
	Version          string     `json:"version"`
	MinecraftVersion string     `json:"minecraft_version"`
	Loader           string     `json:"loader"`
	LoaderVersion    string     `json:"loader_version"`
	JavaMajor        int        `json:"java_major"`
	ProfileID        string     `json:"profile_id,omitempty"`
	Icon             *FileEntry `json:"icon,omitempty"`
	Cover            *FileEntry `json:"cover,omitempty"`
	UpdateDirs       []string   `json:"update_dirs"`
}
