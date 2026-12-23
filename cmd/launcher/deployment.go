package main

import (
	"encoding/json"
	"errors"
	deploymentconfig "github.com/MeguruMacabre/eclyps-pack/config"
	"github.com/MeguruMacabre/eclyps-pack/internal/appdata"
	"os"
	"path/filepath"
)

var appVersion = "0.4.2"

type deployment = deploymentconfig.Config

func loadDeployment(dataDir string) (deployment, error) {
	config, err := deploymentconfig.Load()
	if err != nil {
		return config, err
	}
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return config, err
	}
	path := filepath.Join(dataDir, "deployment.json")
	var addresses struct {
		RepositoryURL      string `json:"repository_url"`
		LocalRepositoryURL string `json:"local_repository_url"`
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		addresses.RepositoryURL, addresses.LocalRepositoryURL = config.RepositoryURL, config.LocalRepositoryURL
		data, err = json.MarshalIndent(addresses, "", "  ")
		if err != nil {
			return config, err
		}
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return config, err
		}
		_, writeErr := f.Write(data)
		closeErr := f.Close()
		if err := errors.Join(writeErr, closeErr); err != nil {
			os.Remove(path)
			return config, err
		}
	} else if err != nil {
		return config, err
	} else if err := json.Unmarshal(data, &addresses); err != nil {
		return config, err
	}
	// A release built with explicit deployment addresses supersedes old embedded
	// defaults. User overrides are still stored separately in settings.json.
	if config.RepositoryURL == "http://127.0.0.1:8080" && addresses.RepositoryURL != "" {
		config.RepositoryURL, config.LocalRepositoryURL = addresses.RepositoryURL, addresses.LocalRepositoryURL
	}
	return config, nil
}

func dataDirectory() (string, error) {
	return appdata.Directory(appdata.Launcher)
}
