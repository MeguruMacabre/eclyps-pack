package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	deploymentconfig "github.com/MeguruMacabre/eclyps-pack/config"
	"github.com/MeguruMacabre/eclyps-pack/internal/selfupdate"
	"golang.org/x/mod/semver"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) == 3 && os.Args[1] == "check-key" {
		data, err := os.ReadFile(os.Args[2])
		must(err)
		key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(data)))
		must(err)
		if len(key) != ed25519.PrivateKeySize {
			log.Fatal("invalid private key")
		}
		cfg, err := deploymentconfig.Load()
		must(err)
		pub := base64.StdEncoding.EncodeToString(ed25519.PrivateKey(key).Public().(ed25519.PublicKey))
		if pub != cfg.UpdatePublicKey {
			log.Fatal("signing key does not match embedded update_public_key; preserve the key used in the installed version")
		}
		if cfg.UpdateEndpoint == "" {
			log.Fatal("update_endpoint is empty")
		}
		fmt.Println("Update public key matches release signing key")
		return
	}

	if len(os.Args) == 3 && os.Args[1] == "keygen" {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		must(err)
		f, err := os.OpenFile(os.Args[2], os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		must(err)
		_, err = f.WriteString(base64.StdEncoding.EncodeToString(priv) + "\n")
		must(err)
		must(f.Close())
		fmt.Println("update_public_key:", base64.StdEncoding.EncodeToString(pub))
		return
	}
	if len(os.Args) != 8 || os.Args[1] != "publish" {
		log.Fatal("usage: release-sign keygen KEY | release-sign check-key KEY | release-sign publish KEY APP PLATFORM VERSION INSTALLER UPDATES_DIR")
	}
	keyData, err := os.ReadFile(os.Args[2])
	must(err)
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(keyData)))
	must(err)
	if len(key) != ed25519.PrivateKeySize {
		log.Fatal("invalid private key")
	}
	app, platform, version, src, out := os.Args[3], os.Args[4], os.Args[5], os.Args[6], os.Args[7]
	if app != "launcher" && app != "host" {
		log.Fatal("invalid app")
	}
	if !semver.IsValid("v"+version) || strings.ContainsAny(platform, "/\\.") {
		log.Fatal("invalid version or platform")
	}
	m, err := selfupdate.ManifestForFile(app, platform, version, src, ed25519.PrivateKey(key))
	must(err)
	dir := filepath.Join(out, app, platform)
	must(os.MkdirAll(dir, 0755))
	dest := filepath.Join(dir, m.Filename)
	in, err := os.Open(src)
	must(err)
	defer in.Close()
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if os.IsExist(err) {
		old, err := selfupdate.ManifestForFile(app, platform, version, dest, ed25519.PrivateKey(key))
		must(err)
		if old.SHA256 != m.SHA256 {
			log.Fatal("immutable installer already exists")
		}
	} else {
		must(err)
		_, err = f.ReadFrom(in)
		if err != nil {
			f.Close()
			os.Remove(dest)
			must(err)
		}
		must(f.Close())
	}
	data, err := json.MarshalIndent(m, "", "  ")
	must(err)
	temp, err := os.CreateTemp(dir, ".latest-")
	must(err)
	defer os.Remove(temp.Name())
	_, err = temp.Write(data)
	must(err)
	must(temp.Chmod(0644))
	must(temp.Close())
	must(os.Rename(temp.Name(), filepath.Join(dir, "latest.json")))
	fmt.Println("Published", app, platform, version)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
