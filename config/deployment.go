package deployment

import (
	"embed"
	"encoding/json"
	"os"
)

//go:embed deployment*.json
var assets embed.FS

type Config struct {
	RepositoryURL       string `json:"repository_url"`
	LocalRepositoryURL  string `json:"local_repository_url"`
	UpdateLocalEndpoint string `json:"update_local_endpoint"`
	UpdateEndpoint      string `json:"update_endpoint"`
	UpdatePublicKey     string `json:"update_public_key"`
}

func Load() (Config, error) {
	var c Config
	data, err := assets.ReadFile("deployment.json")
	if err != nil {
		return c, err
	}
	if err = json.Unmarshal(data, &c); err != nil {
		return c, err
	}
	data, err = assets.ReadFile("deployment.local.json")
	if err == nil {
		err = json.Unmarshal(data, &c)
	} else if os.IsNotExist(err) {
		err = nil
	}
	return c, err
}
