package minecraft

import (
	"context"
	"errors"
	"fmt"
	"github.com/MeguruMacabre/eclyps-pack/internal/processutil"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
)

type ProcessStatus struct {
	PackID   string
	Running  bool
	PID      int
	ExitCode int
	Stopped  bool
	Error    string
}

type gameProcess struct {
	command  *exec.Cmd
	status   ProcessStatus
	done     chan struct{}
	stopping bool
}

type ProcessManager struct {
	mu      sync.Mutex
	current *gameProcess
}

func (m *ProcessManager) Start(
	packID string,
	command LaunchCommand,
	stdout io.Writer,
	stderr io.Writer,
) (ProcessStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.current != nil && m.current.status.Running {
		return ProcessStatus{}, fmt.Errorf("game is already running")
	}

	cmd := exec.Command(
		command.Executable,
		command.Args...,
	)

	processutil.HideConsole(cmd)
	cmd.Dir = command.Dir
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	if err := cmd.Start(); err != nil {
		return ProcessStatus{}, fmt.Errorf(
			"start game: %w",
			err,
		)
	}

	process := &gameProcess{
		command: cmd,
		done:    make(chan struct{}),
		status: ProcessStatus{
			PackID:   packID,
			Running:  true,
			PID:      cmd.Process.Pid,
			ExitCode: -1,
		},
	}

	m.current = process

	go m.monitor(process)

	return process.status, nil
}

func (m *ProcessManager) monitor(process *gameProcess) {
	err := process.command.Wait()

	m.mu.Lock()
	defer m.mu.Unlock()

	process.status.Running = false
	process.status.ExitCode = process.command.ProcessState.ExitCode()
	process.status.Stopped = process.stopping

	if err != nil && !process.stopping {
		if runtime.GOOS == "windows" && uint32(process.status.ExitCode) == 0xc0000409 && cleanShutdownLogged(process.command.Stdout) {
			// Preserve the actual exit code in status and log; avoid a false operation-failed toast.
		} else {
			process.status.Error = fmt.Sprintf("Minecraft завершился с ошибкой: %v. Подробности в журнале игры.", err)
		}
	}

	close(process.done)
}

func (m *ProcessManager) Status() ProcessStatus {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.current == nil {
		return ProcessStatus{}
	}

	return m.current.status
}

func (m *ProcessManager) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.current == nil || !m.current.status.Running {
		return nil
	}

	process := m.current
	if process.stopping {
		return nil
	}
	process.stopping = true
	if err := requestClose(process.command.Process); err != nil {
		if err := process.command.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
			process.stopping = false
			return err
		}
		return nil
	}
	go func() {
		timer := time.NewTimer(12 * time.Second)
		defer timer.Stop()
		select {
		case <-process.done:
			return
		case <-timer.C:
			_ = process.command.Process.Kill()
		}
	}()

	return nil
}

func (m *ProcessManager) Wait(
	ctx context.Context,
) (ProcessStatus, error) {
	m.mu.Lock()
	process := m.current
	m.mu.Unlock()

	if process == nil {
		return ProcessStatus{}, fmt.Errorf("no game process")
	}

	select {
	case <-process.done:
		m.mu.Lock()
		defer m.mu.Unlock()

		return process.status, nil

	case <-ctx.Done():
		return ProcessStatus{}, ctx.Err()
	}
}

func cleanShutdownLogged(writer io.Writer) bool {
	file, ok := writer.(*os.File)
	if !ok {
		return false
	}
	f, err := os.Open(file.Name())
	if err != nil {
		return false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return false
	}
	start := max(int64(0), info.Size()-128*1024)
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return false
	}
	data, err := io.ReadAll(io.LimitReader(f, 128*1024))
	if err != nil {
		return false
	}
	tail := strings.ToLower(string(data))
	stopping := strings.LastIndex(tail, "stopping!")
	if stopping < 0 {
		return false
	}
	tail = tail[stopping:]
	for _, marker := range []string{"fatal error", "crash report", "exception in thread", "access violation", "reportedexception", "unexpected error"} {
		if strings.Contains(tail, marker) {
			return false
		}
	}
	_, _ = fmt.Fprintln(file, "\nECLYPS: Windows exit 0xc0000409 after Minecraft shutdown; diagnostic exit code retained.")
	return true
}
