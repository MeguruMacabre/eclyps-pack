package main

import (
	"embed"
	"fmt"
	"github.com/MeguruMacabre/eclyps-pack/internal/appdata"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/MeguruMacabre/eclyps-pack/internal/processutil"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

//go:embed all:ui all:payload
var assets embed.FS

var product = "ECLYPS PACK"
var appID = "eclyps-launcher"
var appVersion = "0.4.2"

type SetupInfo struct {
	Product, Version, Directory string
	Existing                    bool
	Uninstall                   bool
	DataDirectories             []string
}
type SetupService struct {
	app     *application.App
	mu      sync.Mutex
	running bool
	window  application.Window
	removed bool
}

func registeredPath() string {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `Software\ECLYPS\`+appID, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return ""
	}
	defer key.Close()
	value, _, _ := key.GetStringValue("InstallDir")
	if filepath.IsAbs(value) {
		return filepath.Clean(value)
	}
	return ""
}
func productPath(parent string) (string, error) {
	parent = strings.TrimSpace(parent)
	if parent == "" || !filepath.IsAbs(parent) || strings.ContainsAny(parent, "\r\n\x00\"") {
		return "", fmt.Errorf("Выберите корректный абсолютный путь")
	}
	path := filepath.Clean(parent)
	// Preserve existing installs from earlier versions, including custom names.
	if strings.EqualFold(path, registeredPath()) || strings.EqualFold(filepath.Base(path), product) {
		return path, nil
	}
	return filepath.Join(path, product), nil
}
func (s *SetupService) Info() SetupInfo {
	old := registeredPath()
	if old != "" {
		dirs, _ := appdata.DataDirectories(role())
		return SetupInfo{Product: product, Version: appVersion, Directory: old, Existing: true, Uninstall: mode == "uninstall", DataDirectories: dirs}
	}
	pf := os.Getenv("ProgramW6432")
	if pf == "" {
		pf = os.Getenv("ProgramFiles")
	}
	if pf == "" {
		pf = `C:\Program Files`
	}
	return SetupInfo{Product: product, Version: appVersion, Directory: filepath.Join(pf, "ECLYPS", product), Uninstall: mode == "uninstall"}
}
func (s *SetupService) Browse(current string) (string, error) {
	dir := filepath.Dir(current)
	if _, err := os.Stat(dir); err != nil {
		dir = filepath.VolumeName(current) + `\`
	}
	selected, err := s.app.Dialog.OpenFile().AttachToWindow(s.window).CanChooseFiles(false).CanChooseDirectories(true).CanCreateDirectories(true).SetTitle("Выберите родительскую папку").SetDirectory(dir).PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	if selected == "" {
		return current, nil
	}
	return productPath(selected)
}
func (s *SetupService) Normalize(path string) (string, error) { return productPath(path) }
func (s *SetupService) Install(path string) error {
	if mode != "install" {
		return fmt.Errorf("недопустимая операция")
	}
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return fmt.Errorf("Установка уже выполняется")
	}
	s.running = true
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.running = false; s.mu.Unlock() }()
	dest, err := productPath(path)
	if err != nil {
		return err
	}
	if current := registeredPath(); current != "" && !strings.EqualFold(dest, current) {
		return fmt.Errorf("Обновление устанавливается в текущий каталог приложения: %s", current)
	}
	// A different path must be a dedicated application folder, never an arbitrary root.
	if err := waitWritable(filepath.Join(dest, appID+".exe")); err != nil {
		return err
	}
	payload, err := assets.ReadFile("payload/installer.exe")
	if err != nil {
		return err
	}
	temp, err := os.MkdirTemp("", "eclyps-setup-")
	if err != nil {
		return err
	}
	defer cleanupAfterExit(temp)
	exe := filepath.Join(temp, "install.exe")
	if err := os.WriteFile(exe, payload, 0600); err != nil {
		return err
	}
	cmd := exec.Command(exe)
	processutil.HideConsole(cmd)
	// The NSIS /D option is deliberately last and unquoted, including spaces.
	cmd.SysProcAttr.CmdLine = `"` + exe + `" /S /D=` + dest
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Не удалось установить приложение. Закройте ECLYPS и повторите: %w", err)
	}
	if info, err := os.Stat(filepath.Join(dest, appID+".exe")); err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("Файл приложения не найден после установки")
	}
	return nil
}
func (s *SetupService) Uninstall(full bool) error {
	if mode != "uninstall" {
		return fmt.Errorf("недопустимая операция")
	}
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return fmt.Errorf("операция уже выполняется")
	}
	s.running = true
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.running = false; s.mu.Unlock() }()
	if !s.removed {
		if err := removeApplication(registeredPath()); err != nil {
			return err
		}
		s.removed = true
	}
	if err := appdata.Cleanup(role(), full); err != nil {
		return fmt.Errorf("приложение удалено, но некоторые данные заняты. Закройте игру и повторите очистку: %w", err)
	}
	return nil
}

func (s *SetupService) Close() error {
	s.mu.Lock()
	running := s.running
	s.mu.Unlock()
	if running {
		return fmt.Errorf("Дождитесь окончания установки")
	}
	s.app.Quit()
	return nil
}
func hasWebView() bool {
	const key = `SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`
	for _, root := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
		for _, view := range []uint32{registry.WOW64_32KEY, registry.WOW64_64KEY} {
			k, err := registry.OpenKey(root, key, registry.QUERY_VALUE|view)
			if err != nil {
				continue
			}
			v, _, _ := k.GetStringValue("pv")
			k.Close()
			if v != "" && v != "0.0.0.0" {
				return true
			}
		}
	}
	return false
}
func ensureWebView() error {
	if hasWebView() {
		return nil
	}
	data, err := assets.ReadFile("payload/webview.exe")
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "eclyps-webview-")
	if err != nil {
		return err
	}
	defer cleanupAfterExit(dir)
	path := filepath.Join(dir, "WebView2Setup.exe")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	cmd := exec.Command(path, "/silent", "/install")
	processutil.HideConsole(cmd)
	if err := cmd.Run(); err != nil {
		return err
	}
	if !hasWebView() {
		return fmt.Errorf("WebView2 Runtime не обнаружен после установки")
	}
	return nil
}
func fatal(err error) {
	title, _ := windows.UTF16PtrFromString(product)
	text, _ := windows.UTF16PtrFromString(err.Error())
	windows.MessageBox(0, text, title, windows.MB_OK|windows.MB_ICONERROR)
}
func main() {
	started, err := launchMaintenance()
	if err != nil {
		fatal(err)
		return
	}
	if started {
		return
	}
	if mode == "uninstall" {
		exe, err := os.Executable()
		if err != nil {
			fatal(err)
			return
		}
		dir := filepath.Dir(exe)
		// Never remove arbitrary directories passed on a command line.
		if len(os.Args) == 3 && os.Args[1] == "--temporary" &&
			strings.HasPrefix(filepath.Base(dir), "eclyps-maintenance-") &&
			strings.EqualFold(filepath.Dir(dir), filepath.Clean(os.TempDir())) &&
			strings.EqualFold(filepath.Base(exe), "maintenance.exe") {
			defer cleanupAfterExit(dir)
		} else {
			fatal(fmt.Errorf("некорректный запуск деинсталлятора"))
			return
		}
		if !hasWebView() {
			title, _ := windows.UTF16PtrFromString(product)
			message, _ := windows.UTF16PtrFromString("Удалить приложение? Сборки, миры и настройки останутся.")
			answer, _ := windows.MessageBox(0, message, title, windows.MB_YESNO|windows.MB_ICONQUESTION)
			if answer == 6 {
				if err := (&SetupService{}).Uninstall(false); err != nil {
					fatal(err)
				}
			}
			return
		}
	} else if err := ensureWebView(); err != nil {
		fatal(fmt.Errorf("Не удалось подготовить WebView2: %w", err))
		return
	}
	ui, err := fs.Sub(assets, "ui")
	if err != nil {
		fatal(err)
		return
	}
	profile, err := os.MkdirTemp("", "eclyps-profile-")
	if err != nil {
		fatal(err)
		return
	}
	defer cleanupAfterExit(profile)
	s := &SetupService{}
	icon, _ := assets.ReadFile("ui/icon.png")
	app := application.New(application.Options{Windows: application.WindowsOptions{WebviewUserDataPath: profile}, Name: product + " Setup", Icon: icon, Services: []application.Service{application.NewService(s)}, Assets: application.AssetOptions{Handler: application.AssetFileServerFS(ui)}})
	s.app = app
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{Title: product + " Setup", Width: 900, Height: 510, MinWidth: 900, MinHeight: 510, DisableResize: true, Frameless: true, BackgroundColour: application.NewRGB(22, 22, 29), URL: "/"})
	s.window = win
	win.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		s.mu.Lock()
		running := s.running
		s.mu.Unlock()
		if running {
			event.Cancel()
		}
	})
	if err := app.Run(); err != nil {
		fatal(err)
	}
}
