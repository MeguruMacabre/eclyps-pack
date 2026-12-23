package minecraft

type LaunchRequest struct {
	ProfileID      string
	RuntimeDir     string
	GameDir        string
	JavaExecutable string
	Username       string
	UUID           string
	AccessToken    string
	Demo           bool
	JVMArgs        []string
}

type LaunchCommand struct {
	Executable string
	Args       []string
	Dir        string
}

type CommandBuilder interface {
	Build(req LaunchRequest) (LaunchCommand, error)
}
