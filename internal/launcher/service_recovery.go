package launcher

import (
	"context"
	"os"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

type RecoveryResult struct {
	PackID    string
	Recovered bool
	Problem   string
}

func (s *Service) RecoverPending(
	ctx context.Context,
) ([]RecoveryResult, error) {
	ctx, finish, err := s.begin(ctx, "recovering", "", true)
	if err != nil {
		return nil, err
	}
	defer finish()

	entries, err := os.ReadDir(s.options.InstancesDir)
	if err != nil {
		return nil, err
	}

	var results []RecoveryResult

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return results, err
		}

		if !entry.IsDir() || !pack.ValidID(entry.Name()) {
			continue
		}

		dir := filepath.Join(
			s.options.InstancesDir,
			entry.Name(),
		)

		recovered, err := RecoverUpdate(dir)

		if err != nil {
			results = append(results, RecoveryResult{
				PackID:  entry.Name(),
				Problem: err.Error(),
			})
			continue
		}

		if recovered {
			results = append(results, RecoveryResult{
				PackID:    entry.Name(),
				Recovered: true,
			})
		}
	}

	return results, nil
}
