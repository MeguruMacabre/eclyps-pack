package main

import (
	"context"
	"fmt"
	"github.com/MeguruMacabre/eclyps-pack/internal/desktopwindow"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"github.com/MeguruMacabre/eclyps-pack/internal/java"
	"github.com/MeguruMacabre/eclyps-pack/internal/launcher"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/selfupdate"
	"github.com/MeguruMacabre/eclyps-pack/internal/settings"
)

type DesktopService struct {
	ratio      *desktopwindow.Ratio
	core       *launcher.Service
	dataDir    string
	deployment deployment
	updater    *selfupdate.Manager
	updatePath string
	quit       func()
	mu         sync.Mutex
	busy       string
	cancel     context.CancelFunc
	progress   launcher.InstallProgress
}

type DesktopState struct {
	Core     launcher.ServiceState
	Busy     string
	Progress launcher.InstallProgress
}

type Preferences struct {
	Settings                  settings.Settings
	TotalRAM                  int
	RecommendedRAM            int
	DefaultRepositoryURL      string
	DefaultLocalRepositoryURL string
	Version                   string
	UpdaterConfigured         bool
}

type ActionResult struct {
	Message      string
	Verification *launcher.VerifyResult
	Java         *java.ManagedStatus
}

func (s *DesktopService) GetSettings() settings.Settings { return s.core.Settings() }

func (s *DesktopService) GetPreferences() (Preferences, error) {
	total, err := settings.TotalMemory()
	if err != nil {
		return Preferences{}, err
	}
	return Preferences{Settings: s.core.Settings(), TotalRAM: int(total / settings.GiB), RecommendedRAM: settings.DefaultRAM(total), DefaultRepositoryURL: s.deployment.RepositoryURL, DefaultLocalRepositoryURL: s.deployment.LocalRepositoryURL, Version: appVersion, UpdaterConfigured: s.updater != nil}, nil
}

func (s *DesktopService) SaveSettings(value settings.Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.busy != "" {
		return fmt.Errorf("operation in progress")
	}
	return s.core.SaveSettings(value)
}

func (s *DesktopService) GetState() DesktopState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return DesktopState{Core: s.core.State(), Busy: s.busy, Progress: s.progress}
}

func (s *DesktopService) GetCatalog() (launcher.CatalogResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return s.core.Catalog(ctx)
}

func (s *DesktopService) begin(action string) (context.Context, func(), error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.busy != "" {
		return nil, nil, fmt.Errorf("operation in progress: %s", s.busy)
	}
	if s.core.State().Game.Running {
		return nil, nil, fmt.Errorf("close Minecraft before continuing")
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.busy, s.cancel, s.progress = action, cancel, launcher.InstallProgress{Stage: action}
	return ctx, func() {
		cancel()
		s.mu.Lock()
		s.busy, s.cancel, s.progress = "", nil, launcher.InstallProgress{}
		s.mu.Unlock()
	}, nil
}

func (s *DesktopService) report(p launcher.InstallProgress) {
	s.mu.Lock()
	s.progress = p
	s.mu.Unlock()
}

func (s *DesktopService) javaReport(p download.Progress) {
	s.report(launcher.InstallProgress{Stage: "java", StepCurrent: p.Downloaded, StepTotal: p.Total, Detail: "Temurin"})
}

func (s *DesktopService) Cancel() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel == nil {
		return false
	}
	s.cancel()
	return true
}

func (s *DesktopService) RunAction(action, id string) (ActionResult, error) {
	ctx, finish, err := s.begin(action)
	if err != nil {
		return ActionResult{}, err
	}
	defer finish()
	result := ActionResult{}
	switch action {
	case "install":
		_, err = s.core.Install(ctx, id, s.report)
	case "update":
		_, err = s.core.Update(ctx, id, s.report)
	case "verify":
		var verified launcher.VerifyResult
		verified, err = s.core.Verify(ctx, id, func(p launcher.VerifyProgress) {
			s.report(launcher.InstallProgress{Stage: "verifying", File: p.File, Total: p.Total, Processed: p.Processed})
		})
		result.Verification = &verified
	case "repair":
		var restored launcher.RepairResult
		restored, err = s.core.Repair(ctx, id, s.report)
		result.Message = fmt.Sprintf("Восстановлено: %d. Пропущено: %d", restored.Restored, len(restored.Skipped))
	case "repair_game":
		err = s.core.RepairGame(ctx, id, s.report)
	case "reinstall":
		var reinstalled launcher.ReinstallResult
		reinstalled, err = s.core.Reinstall(ctx, id, s.report)
		result.Message = "Резервная копия: " + reinstalled.BackupDir
	case "delete":
		err = s.core.Delete(ctx, id)
	case "play":
		err = s.play(ctx, id)
	default:
		err = fmt.Errorf("unknown action")
	}
	return result, err
}

func (s *DesktopService) play(ctx context.Context, id string) error {
	if !pack.ValidID(id) {
		return fmt.Errorf("invalid pack ID")
	}
	logDir := filepath.Join(s.dataDir, "logs")
	if err := os.MkdirAll(logDir, 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(logDir, id+".log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	_, err = s.core.Launch(ctx, id, launcher.LaunchSession{}, f, f, s.javaReport)
	if err != nil {
		f.Close()
		return err
	}
	go func() { defer f.Close(); _, _ = s.core.WaitGame(context.Background()) }()
	return nil
}

func (s *DesktopService) OpenFolder(id string) error {
	dir, err := s.core.PackDirectory(id)
	if err != nil {
		return err
	}
	return openDirectory(dir)
}

func openDirectory(dir string) error {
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

func (s *DesktopService) GetJava(major int, check bool) (java.ManagedStatus, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	return s.core.JavaStatus(ctx, major, check)
}

func (s *DesktopService) JavaAction(action string, major int) (java.ManagedStatus, error) {
	if major != 21 {
		return java.ManagedStatus{}, fmt.Errorf("unsupported Java major")
	}
	ctx, finish, err := s.begin(action + "_java")
	if err != nil {
		return java.ManagedStatus{}, err
	}
	defer finish()
	switch action {
	case "install":
		return s.core.InstallJava(ctx, major, s.javaReport)
	case "delete":
		return java.ManagedStatus{}, s.core.DeleteJava(ctx, major)
	default:
		return java.ManagedStatus{}, fmt.Errorf("unknown Java action")
	}
}

func (s *DesktopService) GetArtwork(entry pack.FileEntry) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	return s.core.Artwork(ctx, entry)
}

func (s *DesktopService) CheckLauncherUpdate() (string, error) {
	if s.updater == nil {
		return "", fmt.Errorf("launcher update channel is not configured")
	}
	ctx, finish, err := s.begin("checking_launcher")
	if err != nil {
		return "", err
	}
	defer finish()
	ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	release, err := s.updater.Check(ctx)
	if err != nil || release == nil {
		return "", err
	}
	return release.Version, nil
}

func (s *DesktopService) InstallLauncherUpdate() error {
	if s.updater == nil {
		return fmt.Errorf("launcher update channel is not configured")
	}
	ctx, finish, err := s.begin("updating_launcher")
	if err != nil {
		return err
	}
	defer finish()
	path, err := s.updater.Download(ctx, func(p download.Progress) {
		s.report(launcher.InstallProgress{Stage: "updating_launcher", StepCurrent: p.Downloaded, StepTotal: p.Total, Detail: "Установщик"})
	})
	if err == nil {
		s.updatePath = path
	}
	return err
}

func (s *DesktopService) RestartLauncher() error {
	if s.updater == nil {
		return fmt.Errorf("launcher update channel is not configured")
	}
	ctx, finish, err := s.begin("restarting_launcher")
	if err != nil {
		return err
	}
	defer finish()
	if err := s.updater.Start(ctx, s.updatePath); err != nil {
		return err
	}
	if s.quit != nil {
		s.quit()
	}
	return nil
}

func (s *DesktopService) GetPanorama(id string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return s.core.Panorama(ctx, id)
}

func (s *DesktopService) ToggleFit() error { return s.ratio.ToggleFit() }
func (s *DesktopService) StopGame() error  { return s.core.StopGame() }

func (s *DesktopService) GetPanoramaFaces(id string) (launcher.PanoramaCapture, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return s.core.PanoramaFaces(ctx, id)
}
