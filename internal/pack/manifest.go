package pack

type FileEntry struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type Manifest struct {
	Metadata Metadata    `json:"metadata"`
	Files    []FileEntry `json:"files"`
}

type CatalogEntry struct {
	Metadata  Metadata `json:"metadata"`
	FileCount int      `json:"file_count"`
	PackSize  int64    `json:"pack_size"`
}
