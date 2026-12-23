package launcher

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
	"github.com/MeguruMacabre/eclyps-pack/internal/settings"
)

type ServiceOptions struct {
	InstancesDir              string
	RuntimesDir               string
	SettingsPath              string
	DefaultRepositoryURL      string
	DefaultLocalRepositoryURL string
}

type ServiceState struct {
	Operation string
	PackID    string
	Game      minecraft.ProcessStatus
}

type Service struct {
	mu sync.Mutex

	options  ServiceOptions
	config   settings.Settings
	defaults settings.Settings

	installer minecraft.Installer
	builder   minecraft.CommandBuilder
	processes minecraft.ProcessManager

	operation string
	packID    string
	cancel    context.CancelFunc
}

func NewService(
	options ServiceOptions,
	installer minecraft.Installer,
	builder minecraft.CommandBuilder,
) (*Service, error) {
	if options.InstancesDir == "" ||
		options.RuntimesDir == "" ||
		options.SettingsPath == "" {
		return nil, fmt.Errorf("service paths are required")
	}

	if installer == nil || builder == nil {
		return nil, fmt.Errorf("minecraft dependencies are required")
	}

	total, err := settings.TotalMemory()
	if err != nil {
		return nil, err
	}

	defaults := settings.Defaults(
		total,
		options.DefaultRepositoryURL,
		options.DefaultLocalRepositoryURL,
	)

	if _, err := repoapi.NewClient(options.DefaultRepositoryURL, ""); err != nil {
		return nil, fmt.Errorf("default repository: %w", err)
	}
	if options.DefaultLocalRepositoryURL != "" {
		if _, err := repoapi.NewClient(options.DefaultLocalRepositoryURL, ""); err != nil {
			return nil, err
		}
	}
	config, err := settings.Load(
		options.SettingsPath,
		defaults,
	)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(
		options.InstancesDir,
		0755,
	); err != nil {
		return nil, err
	}

	return &Service{
		options:   options,
		config:    cloneSettings(config),
		defaults:  defaults,
		installer: installer,
		builder:   builder,
	}, nil
}

func (s *Service) State() ServiceState {
	s.mu.Lock()
	defer s.mu.Unlock()

	return ServiceState{
		Operation: s.operation,
		PackID:    s.packID,
		Game:      s.processes.Status(),
	}
}

func (s *Service) Settings() settings.Settings {
	s.mu.Lock()
	defer s.mu.Unlock()

	return cloneSettings(s.config)
}

func (s *Service) SaveSettings(
	config settings.Settings,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.saveSettingsLocked(config)
}

func (s *Service) ResetRepository() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	config := cloneSettings(s.config)
	config.ResetRepository(s.defaults)

	return s.saveSettingsLocked(config)
}

func (s *Service) saveSettingsLocked(
	config settings.Settings,
) error {
	if s.operation != "" {
		return fmt.Errorf(
			"operation in progress: %s",
			s.operation,
		)
	}

	total, err := settings.TotalMemory()
	if err != nil {
		return err
	}
	if config.RAMGiB > int(total/settings.GiB)-2 {
		return fmt.Errorf("RAM allocation exceeds available limit")
	}
	if err := settings.Save(
		s.options.SettingsPath,
		config,
	); err != nil {
		return err
	}

	s.config = cloneSettings(config)

	return nil
}

func (s *Service) begin(
	ctx context.Context,
	operation string,
	packID string,
	requireStopped bool,
) (context.Context, func(), error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	if s.operation != "" {
		return nil, nil, fmt.Errorf(
			"operation in progress: %s",
			s.operation,
		)
	}

	if requireStopped && s.processes.Status().Running {
		return nil, nil, fmt.Errorf(
			"close Minecraft before continuing",
		)
	}

	ctx, cancel := context.WithCancel(ctx)

	s.operation = operation
	s.packID = packID
	s.cancel = cancel

	finish := func() {
		cancel()

		s.mu.Lock()
		defer s.mu.Unlock()

		s.operation = ""
		s.packID = ""
		s.cancel = nil
	}

	return ctx, finish, nil
}

func (s *Service) CancelOperation() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cancel == nil {
		return false
	}

	s.cancel()

	return true
}

func (s *Service) connect(
	ctx context.Context,
) (repoapi.Connection, error) {
	config := s.Settings()

	primary, local := config.RepositoryURL, config.LocalRepositoryURL
	if primary == "" {
		primary = s.options.DefaultRepositoryURL
	}
	if local == "" {
		local = s.options.DefaultLocalRepositoryURL
	}
	return repoapi.Connect(ctx, primary, local)
}

func (s *Service) openInstance(
	id string,
) (pack.Instance, error) {
	if !pack.ValidID(id) {
		return pack.Instance{}, fmt.Errorf("invalid pack ID")
	}

	dir := filepath.Join(s.options.InstancesDir, id)

	info, err := os.Lstat(dir)
	if err != nil {
		return pack.Instance{}, err
	}

	if !info.IsDir() {
		return pack.Instance{}, fmt.Errorf(
			"invalid instance directory",
		)
	}

	return pack.Open(dir)
}

func cloneSettings(config settings.Settings) settings.Settings {
	config.JVMArgs = slices.Clone(config.JVMArgs)

	return config
}
