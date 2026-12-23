package main

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/MeguruMacabre/eclyps-pack/internal/appdata"
	"github.com/MeguruMacabre/eclyps-pack/internal/processutil"
	"golang.org/x/sys/windows"
)

var mode = "install"

func role() appdata.Role {
	if appID == "eclyps-host" {
		return appdata.Host
	}
	return appdata.Launcher
}

func waitWritable(path string) error {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	deadline := time.Now().Add(20 * time.Second)
	for {
		handle, err := windows.CreateFile(name, windows.GENERIC_WRITE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
		if err == nil {
			windows.CloseHandle(handle)
			return nil
		}
		if errors.Is(err, windows.ERROR_FILE_NOT_FOUND) || errors.Is(err, windows.ERROR_PATH_NOT_FOUND) {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("закройте %s и повторите: %w", product, err)
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// A temporary process owns the profile and can remove it once WebView2 has
// released its files. The temporary uninstaller itself is removed after exit.
func cleanupAfterExit(dir string) {
	if err := os.RemoveAll(dir); err == nil {
		return
	}
	sys, err := windows.GetSystemDirectory()
	if err != nil {
		return
	}
	powershell := filepath.Join(sys, "WindowsPowerShell", "v1.0", "powershell.exe")
	if _, err := os.Stat(powershell); err != nil {
		return
	}
	literal := "'" + strings.ReplaceAll(dir, "'", "''") + "'"
	code := fmt.Sprintf("Wait-Process -Id %d -Timeout 120 -ErrorAction SilentlyContinue; for ($i=0; $i -lt 30; $i++) { Remove-Item -LiteralPath %s -Recurse -Force -ErrorAction SilentlyContinue; if (!(Test-Path -LiteralPath %s)) { break }; Start-Sleep -Seconds 1 }", os.Getpid(), literal, literal)
	chars := utf16.Encode([]rune(code))
	buf := make([]byte, len(chars)*2)
	for i, char := range chars {
		binary.LittleEndian.PutUint16(buf[i*2:], char)
	}
	cmd := exec.Command(powershell, "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-EncodedCommand", base64.StdEncoding.EncodeToString(buf))
	cmd.Dir = sys
	processutil.HideConsole(cmd)
	if cmd.Start() == nil {
		_ = cmd.Process.Release()
	}
}

func copyExecutable(source, dest string) error {
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	return os.WriteFile(dest, data, 0600)
}

// Run a copy of the installed uninstaller outside the installation directory,
// so the native backend can remove the original executable.
func launchMaintenance() (bool, error) {
	if mode != "uninstall" {
		return false, nil
	}
	if len(os.Args) == 3 && os.Args[1] == "--temporary" {
		pid, err := strconv.ParseUint(os.Args[2], 10, 32)
		if err != nil {
			return false, err
		}
		if handle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid)); err == nil {
			windows.WaitForSingleObject(handle, 10000)
			windows.CloseHandle(handle)
		}
		return false, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return false, err
	}
	if dir := registeredPath(); dir == "" || !strings.EqualFold(filepath.Clean(exe), filepath.Join(dir, "uninstall.exe")) {
		return false, fmt.Errorf("не найден зарегистрированный каталог %s", product)
	}
	temp, err := os.MkdirTemp("", "eclyps-maintenance-")
	if err != nil {
		return false, err
	}
	dest := filepath.Join(temp, "maintenance.exe")
	if err := copyExecutable(exe, dest); err != nil {
		_ = os.RemoveAll(temp)
		return false, err
	}
	cmd := exec.Command(dest, "--temporary", strconv.Itoa(os.Getpid()))
	cmd.Dir = temp
	processutil.HideConsole(cmd)
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(temp)
		return false, err
	}
	_ = cmd.Process.Release()
	return true, nil
}

func removeApplication(dir string) error {
	if dir == "" || !strings.EqualFold(dir, registeredPath()) {
		return fmt.Errorf("не найден зарегистрированный каталог приложения")
	}
	if err := waitWritable(filepath.Join(dir, appID+".exe")); err != nil {
		return err
	}
	temp, err := os.MkdirTemp("", "eclyps-uninstall-")
	if err != nil {
		return err
	}
	defer cleanupAfterExit(temp)
	core := filepath.Join(temp, "uninstall-core.exe")
	if err := copyExecutable(filepath.Join(dir, "uninstall-core.exe"), core); err != nil {
		return err
	}
	cmd := exec.Command(core)
	cmd.Dir = temp
	processutil.HideConsole(cmd)
	cmd.SysProcAttr.CmdLine = `"` + core + `" /S _?=` + dir
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("не удалось удалить приложение: %w", err)
	}
	for _, name := range []string{appID + ".exe", "uninstall.exe", "uninstall-core.exe"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("не удалось удалить %s", name)
		}
	}
	if registeredPath() != "" {
		return fmt.Errorf("не удалось удалить запись об установке")
	}
	return nil
}
