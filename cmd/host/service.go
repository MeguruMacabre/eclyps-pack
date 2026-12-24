package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	deploymentconfig "github.com/MeguruMacabre/eclyps-pack/config"
	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"github.com/MeguruMacabre/eclyps-pack/internal/selfupdate"
	"github.com/syaniclauncher/minecraft-lib-golang/mcl"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/MeguruMacabre/eclyps-pack/internal/desktopwindow"
	"github.com/MeguruMacabre/eclyps-pack/internal/host"
	"github.com/MeguruMacabre/eclyps-pack/internal/java"
	"github.com/MeguruMacabre/eclyps-pack/internal/launcher"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft/mcladapter"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
	"github.com/MeguruMacabre/eclyps-pack/internal/settings"
)

type Config struct {
	RepositoryURL string
	AdminKey      string
	Username      string
	RAMGiB        int
	GC            settings.GarbageCollector
	JVMArgs       []string
}
type Draft struct {
	Name       string
	Version    string
	Minecraft  string
	Loader     string
	UpdateDirs []string
	Icon       string
	Cover      string
}
type LocalPack struct {
	Metadata pack.Metadata
	Icon     string
	Cover    string
	Folders  []string
	Prepared bool
	Testing  bool
}
type Preview struct {
	Changed   bool
	Conflict  bool
	Published string
	Added     int
	Modified  int
	Removed   int
}
type State struct {
	Busy    string
	Detail  string
	Current int64
	Total   int64
	Game    minecraft.ProcessStatus
}
type HostService struct {
	dir      string
	ratio    *desktopwindow.Ratio
	mu       sync.Mutex
	config   Config
	progress State
	cancel   context.CancelFunc
	game     minecraft.ProcessManager
	updater  *selfupdate.Manager
	quit     func()
}

func newHost(dir string) (*HostService, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(dir, "instances"), 0700); err != nil {
		return nil, err
	}
	mem, _ := settings.TotalMemory()
	deployment, err := deploymentconfig.Load()
	if err != nil {
		return nil, err
	}
	cfg := Config{RepositoryURL: deployment.RepositoryURL, AdminKey: os.Getenv("ECLYPS_ADMIN_KEY"), RAMGiB: settings.DefaultRAM(mem), GC: settings.G1GC}
	data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if err == nil {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return &HostService{dir: dir, config: cfg}, nil
}
func (s *HostService) GetConfig() Config { s.mu.Lock(); defer s.mu.Unlock(); return s.config }
func (s *HostService) SaveConfig(c Config) error {
	_, err := repoapi.NewClient(c.RepositoryURL, c.AdminKey)
	if err != nil {
		return err
	}
	cfg := settings.Settings{Username: c.Username, RAMGiB: c.RAMGiB, GC: c.GC, JVMArgs: c.JVMArgs, RepositoryURL: c.RepositoryURL}
	if err := cfg.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil || s.game.Status().Running {
		return fmt.Errorf("operation in progress")
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	p := filepath.Join(s.dir, "settings.json")
	if err := os.WriteFile(p, data, 0600); err != nil {
		return err
	}
	s.config = c
	return nil
}
func (s *HostService) GetState() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.progress
	p.Game = s.game.Status()
	return p
}
func (s *HostService) Platform() string { return pack.Platform() }
func (s *HostService) ToggleFit() error { return s.ratio.ToggleFit() }
func (s *HostService) begin(name string) (context.Context, func(), error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil || s.game.Status().Running {
		return nil, nil, fmt.Errorf("operation in progress or Minecraft running")
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.progress = State{Busy: name}
	return ctx, func() { cancel(); s.mu.Lock(); s.cancel = nil; s.progress = State{}; s.mu.Unlock() }, nil
}
func (s *HostService) Cancel() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel == nil {
		return false
	}
	s.cancel()
	return true
}
func (s *HostService) report(detail string, current, total int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.progress.Detail = detail
	s.progress.Current = current
	s.progress.Total = total
}
func (s *HostService) client() (*repoapi.Client, error) {
	c := s.GetConfig()
	return repoapi.NewClient(c.RepositoryURL, c.AdminKey)
}
func (s *HostService) open(id string) (pack.Instance, error) {
	if !pack.ValidID(id) {
		return pack.Instance{}, fmt.Errorf("invalid pack ID")
	}
	return pack.Open(filepath.Join(s.dir, "instances", id))
}
func (s *HostService) GetPack(id string) (LocalPack, error) {
	i, err := s.open(id)
	if err != nil {
		return LocalPack{}, err
	}
	m := LocalPack{Metadata: i.Metadata, Folders: []string{}}
	_, err = pack.LoadRuntime(i)
	m.Prepared = err == nil
	_, err = os.Stat(filepath.Join(s.dir, "testing", id, "pack.json"))
	m.Testing = err == nil
	files, err := os.ReadDir(i.PackDir())
	if err != nil {
		return m, err
	}
	for _, f := range files {
		if f.IsDir() {
			m.Folders = append(m.Folders, f.Name())
		}
	}
	sort.Strings(m.Folders)
	for _, name := range []string{"icon.png", "cover.png"} {
		if entry, err := pack.ReadArtwork(i, name); err == nil && entry != nil {
			data, err := os.ReadFile(filepath.Join(i.Dir, "artwork", name))
			if err == nil {
				value := "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
				if name == "icon.png" {
					m.Icon = value
				} else {
					m.Cover = value
				}
			}
		}
	}
	return m, nil
}
func contains(items []string, v string) bool {
	for _, item := range items {
		if item == v {
			return true
		}
	}
	return false
}
func (s *HostService) GetList() ([]pack.Metadata, error) {
	entries, err := os.ReadDir(filepath.Join(s.dir, "instances"))
	if err != nil {
		return nil, err
	}
	out := []pack.Metadata{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		i, err := s.open(e.Name())
		if err == nil {
			out = append(out, i.Metadata)
		}
	}
	sort.Slice(out, func(a, b int) bool { return strings.ToLower(out[a].Name) < strings.ToLower(out[b].Name) })
	return out, nil
}

var slug = regexp.MustCompile("[^a-z0-9]+")
var exactLoader = regexp.MustCompile("^21\\.1\\.[0-9]+$")

func (s *HostService) Create(d Draft) (LocalPack, error) {
	ctx, finish, err := s.begin("Создание сборки")
	if err != nil {
		return LocalPack{}, err
	}
	defer finish()
	id := strings.Trim(slug.ReplaceAllString(strings.ToLower(d.Name), "-"), "-")
	if id == "" {
		return LocalPack{}, fmt.Errorf("use a name containing Latin letters or digits")
	}
	if d.Minecraft != "1.21.1" || !exactLoader.MatchString(d.Loader) {
		return LocalPack{}, fmt.Errorf("choose Minecraft 1.21.1 and exact NeoForge 21.1.x")
	}
	if _, err := host.NextVersion(d.Version); err != nil {
		return LocalPack{}, err
	}
	meta := pack.Metadata{ID: id + "-" + pack.Platform(), Name: strings.TrimSpace(d.Name), Version: d.Version, MinecraftVersion: d.Minecraft, Loader: "neoforge", LoaderVersion: d.Loader, JavaMajor: 21, ProfileID: "neoforge-" + d.Loader, Platform: pack.Platform(), UpdateDirs: []string{"mods", "kubejs"}}
	if err := (pack.Manifest{Metadata: meta}).Validate(); err != nil {
		return LocalPack{}, err
	}
	i, err := pack.Create(filepath.Join(s.dir, "instances"), meta)
	if err != nil {
		return LocalPack{}, err
	}
	if err := saveArt(i, "icon.png", d.Icon); err != nil {
		return LocalPack{}, err
	}
	if err := saveArt(i, "cover.png", d.Cover); err != nil {
		return LocalPack{}, err
	}
	if err := host.PrepareBundle(ctx, &i, mcladapter.Installer{}, filepath.Join(s.dir, "runtimes"), s.report); err != nil {
		return LocalPack{}, fmt.Errorf("local instance saved; use Prepare Runtime to retry: %w", err)
	}
	return s.GetPack(meta.ID)
}
func saveArt(i pack.Instance, name, value string) error {
	if value == "" {
		return nil
	}
	path := filepath.Join(i.Dir, "artwork", name)
	if value == "remove" {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	_, value, _ = strings.Cut(value, ",")
	if len(value) > pack.MaxArtworkBytes*2 {
		return fmt.Errorf("artwork too large")
	}
	data, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return err
	}
	if len(data) > pack.MaxArtworkBytes {
		return fmt.Errorf("artwork too large")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 {
		return fmt.Errorf("choose PNG up to 4096x4096")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
func (s *HostService) Save(id string, d Draft) (LocalPack, error) {
	_, finish, err := s.begin("Сохранение")
	if err != nil {
		return LocalPack{}, err
	}
	defer finish()
	i, err := s.open(id)
	if err != nil {
		return LocalPack{}, err
	}
	i.Metadata.Name = strings.TrimSpace(d.Name)
	// The next release version is assigned during publication.
	i.Metadata.UpdateDirs = d.UpdateDirs
	if err := (pack.Manifest{Metadata: i.Metadata}).Validate(); err != nil {
		return LocalPack{}, err
	}
	if err := saveArt(i, "icon.png", d.Icon); err != nil {
		return LocalPack{}, err
	}
	if err := saveArt(i, "cover.png", d.Cover); err != nil {
		return LocalPack{}, err
	}
	i.Metadata.Icon, err = pack.ReadArtwork(i, "icon.png")
	if err != nil {
		return LocalPack{}, err
	}
	i.Metadata.Cover, err = pack.ReadArtwork(i, "cover.png")
	if err != nil {
		return LocalPack{}, err
	}
	if err := i.SaveMetadata(); err != nil {
		return LocalPack{}, err
	}
	return s.GetPack(id)
}
func (s *HostService) Reload(id string) (Preview, error) {
	ctx, finish, err := s.begin("Проверка изменений")
	if err != nil {
		return Preview{}, err
	}
	defer finish()
	i, err := s.open(id)
	if err != nil {
		return Preview{}, err
	}
	p, err := host.PreviewLocal(ctx, i)
	if err != nil {
		return Preview{}, err
	}
	r := Preview{Changed: p.Changed(), Conflict: false, Added: len(p.Publication.Added), Modified: len(p.Publication.Modified), Removed: len(p.Publication.Removed)}
	if p.Previous != nil {
		r.Published = p.Previous.Metadata.Version
	}
	return r, nil
}
func (s *HostService) Publish(id string) error {
	ctx, finish, err := s.begin("Публикация")
	if err != nil {
		return err
	}
	defer finish()
	i, err := s.open(id)
	if err != nil {
		return err
	}
	client, err := s.client()
	if err != nil {
		return err
	}
	_, err = host.PublishVersioned(ctx, i, client, func(p host.PublishProgress) { s.report(p.Stage+" · "+p.File, int64(p.Processed), int64(p.Total)) })
	return err
}
func (s *HostService) Prepare(id string) error {
	ctx, finish, err := s.begin("Подготовка игры")
	if err != nil {
		return err
	}
	defer finish()
	i, err := s.open(id)
	if err != nil {
		return err
	}
	return host.PrepareBundle(ctx, &i, mcladapter.Installer{}, filepath.Join(s.dir, "runtimes"), s.report)
}
func (s *HostService) SyncTest(id string) error {
	ctx, finish, err := s.begin("Синхронизация теста")
	if err != nil {
		return err
	}
	defer finish()
	i, err := s.open(id)
	if err != nil {
		return err
	}
	if i.Metadata.Platform != pack.Platform() {
		return fmt.Errorf("тестовый запуск доступен только на платформе %s", i.Metadata.Platform)
	}

	_, err = host.SyncTest(ctx, i, filepath.Join(s.dir, "testing"), s.report)
	return err
}
func (s *HostService) Play(id string) error {
	ctx, finish, err := s.begin("Запуск игры")
	if err != nil {
		return err
	}
	defer finish()
	i, err := s.open(id)
	if err != nil {
		return err
	}
	if i.Metadata.Platform != pack.Platform() {
		return fmt.Errorf("тестовый запуск доступен только на платформе %s", i.Metadata.Platform)
	}

	c := s.GetConfig()
	if c.Username == "" {
		return fmt.Errorf("set your nickname in Host settings")
	}
	test, err := host.SyncTest(ctx, i, filepath.Join(s.dir, "testing"), s.report)
	if err != nil {
		return err
	}
	r, err := pack.LoadRuntime(i)
	if err != nil {
		return err
	}
	runtimes := filepath.Join(s.dir, "runtimes")
	if _, err := java.InstallArchive(ctx, i.Metadata.JavaMajor, runtimes, filepath.Join(i.RuntimeDir(), r.Java.File.Path), false); err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(test.Dir, "minecraft.log"))
	if err != nil {
		return err
	}
	_, err = launcher.StartGame(ctx, test, mcladapter.CommandBuilder{}, &s.game, launcher.LaunchRequest{Settings: settings.Settings{Username: c.Username, RAMGiB: c.RAMGiB, GC: c.GC, JVMArgs: c.JVMArgs}, RuntimesDir: runtimes}, f, f, nil)
	if err != nil {
		f.Close()
		return err
	}
	go func() { defer f.Close(); _, _ = s.game.Wait(context.Background()) }()
	return nil
}
func (s *HostService) Stop() error { return s.game.Stop() }
func (s *HostService) Delete(id string, testOnly bool) error {
	_, finish, err := s.begin("Удаление")
	if err != nil {
		return err
	}
	defer finish()
	if _, err := s.open(id); err != nil {
		return err
	}
	root := filepath.Join(s.dir, "testing")
	if err := os.RemoveAll(filepath.Join(root, id)); err != nil {
		return err
	}
	if !testOnly {
		return os.RemoveAll(filepath.Join(s.dir, "instances", id))
	}
	return nil
}
func (s *HostService) OpenFolder(id string, test bool) error {
	i, err := s.open(id)
	if err != nil {
		return err
	}
	dir := i.PackDir()
	if test {
		dir = filepath.Join(s.dir, "testing", id, "pack")
	}
	if _, err := os.Stat(dir); err != nil {
		return err
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer.exe", dir)
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func (s *HostService) LoaderVersions() ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	versions, err := mcl.NeoForge.LoaderVersions(ctx, "1.21.1", true)
	path := filepath.Join(s.dir, "loader-versions.json")
	if err == nil && len(versions) > 0 {
		sort.Slice(versions, func(i, j int) bool {
			a, _ := strconv.Atoi(strings.TrimPrefix(versions[i], "21.1."))
			b, _ := strconv.Atoi(strings.TrimPrefix(versions[j], "21.1."))
			return a > b
		})
		data, _ := json.Marshal(versions)
		_ = os.WriteFile(path, data, 0600)
		return versions, nil
	}
	if data, e := os.ReadFile(path); e == nil && json.Unmarshal(data, &versions) == nil && len(versions) > 0 {
		return versions, nil
	}
	if err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("NeoForge versions unavailable")
}

func (s *HostService) Pull(id string) (string, error) {
	ctx, finish, err := s.begin("Синхронизация с Repository")
	if err != nil {
		return "", err
	}
	defer finish()
	i, err := s.open(id)
	if err != nil {
		return "", err
	}
	c, err := s.client()
	if err != nil {
		return "", err
	}
	return host.Pull(ctx, i, c, s.report)
}
func (s *HostService) Copy(id string) (LocalPack, error) {
	ctx, finish, err := s.begin("Копирование")
	if err != nil {
		return LocalPack{}, err
	}
	defer finish()
	i, err := s.open(id)
	if err != nil {
		return LocalPack{}, err
	}
	copy, err := host.Copy(ctx, i)
	if err != nil {
		return LocalPack{}, err
	}
	return s.GetPack(copy.Metadata.ID)
}

func (s *HostService) Version() string { return appVersion }
func (s *HostService) CheckUpdate() (string, error) {
	if s.updater == nil {
		return "", fmt.Errorf("update channel not configured")
	}
	ctx, finish, err := s.begin("Проверка обновления Host")
	if err != nil {
		return "", err
	}
	defer finish()
	m, err := s.updater.Check(ctx)
	if err != nil || m == nil {
		return "", err
	}
	return m.Version, nil
}
func (s *HostService) InstallUpdate() error {
	if s.updater == nil {
		return fmt.Errorf("update channel not configured")
	}
	ctx, finish, err := s.begin("Обновление Host")
	if err != nil {
		return err
	}
	defer finish()
	path, err := s.updater.Download(ctx, func(p download.Progress) { s.report("Установщик", p.Downloaded, p.Total) })
	if err != nil {
		return err
	}
	if err := s.updater.Start(ctx, path); err != nil {
		return err
	}
	if s.quit != nil {
		s.quit()
	}
	return nil
}

func (s *HostService) RemoteVersion(id string) (string, error) {
	ctx, finish, err := s.begin("Проверка публикации")
	if err != nil {
		return "", err
	}
	defer finish()
	c, err := s.client()
	if err != nil {
		return "", err
	}
	return host.RemoteVersion(ctx, pack.Instance{Metadata: pack.Metadata{ID: id}}, c)
}

func (s *HostService) DeletePublication(id, version string) error {
	ctx, finish, err := s.begin("Удаление с Repository")
	if err != nil {
		return err
	}
	defer finish()
	if !pack.ValidID(id) {
		return fmt.Errorf("invalid pack ID")
	}
	c, err := s.client()
	if err != nil {
		return err
	}
	i, err := s.open(id)
	if errors.Is(err, os.ErrNotExist) {
		if err := c.CheckAdmin(ctx); err != nil {
			return err
		}
		return c.DeletePack(ctx, id, version)
	}
	if err != nil {
		return err
	}
	return host.DeletePublication(ctx, i, c, version)
}

func (s *HostService) GetRemoteList() ([]pack.CatalogEntry, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	c, err := s.client()
	if err != nil {
		return nil, err
	}
	if err := c.CheckAdmin(ctx); err != nil {
		return nil, err
	}
	entries, err := c.Catalog(ctx)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return strings.ToLower(entries[i].Metadata.Name) < strings.ToLower(entries[j].Metadata.Name)
	})
	return entries, nil
}

func (s *HostService) Import(id string) (LocalPack, error) {
	ctx, finish, err := s.begin("Загрузка сборки из Repository")
	if err != nil {
		return LocalPack{}, err
	}
	defer finish()
	c, err := s.client()
	if err != nil {
		return LocalPack{}, err
	}
	i, err := host.Import(ctx, filepath.Join(s.dir, "instances"), id, c, s.report)
	if err != nil {
		return LocalPack{}, err
	}
	return s.GetPack(i.Metadata.ID)
}
