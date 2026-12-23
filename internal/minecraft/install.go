package minecraft

import "context"

type InstallRequest struct {
	MinecraftVersion string
	Loader           string
	LoaderVersion    string
	RuntimeDir       string
	JavaExecutable   string
}

type InstallResult struct {
	ProfileID string
}

type Progress struct {
	Stage   string
	Current int64
	Total   int64
}

type Installer interface {
	Install(
		ctx context.Context,
		req InstallRequest,
		report func(Progress),
	) (InstallResult, error)
}
