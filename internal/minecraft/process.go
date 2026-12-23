package minecraft

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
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
		process.status.Error = err.Error()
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

	err := m.current.command.Process.Kill()

	if errors.Is(err, os.ErrProcessDone) {
		return nil
	}

	if err != nil {
		return err
	}

	m.current.stopping = true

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
