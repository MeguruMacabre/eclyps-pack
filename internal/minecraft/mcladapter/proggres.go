package mcladapter

import (
	"sync"

	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft"
	"github.com/syaniclauncher/minecraft-lib-golang/mcl"
)

func newProgress(report func(minecraft.Progress)) *mcl.Progress {
	if report == nil {
		return nil
	}

	var mu sync.Mutex
	var p minecraft.Progress

	return &mcl.Progress{
		Status: func(stage string) {
			switch stage {
			case "Checking Libraries",
				"Checking Assets",
				"Checking Java runtime",
				"Running installer":

				mu.Lock()
				defer mu.Unlock()

				p = minecraft.Progress{
					Stage: stage,
				}

				report(p)
			}
		},

		Max: func(n int) {
			mu.Lock()
			defer mu.Unlock()

			p.Current = 0
			p.Total = int64(n)

			report(p)
		},

		Done: func(n int) {
			mu.Lock()
			defer mu.Unlock()

			if int64(n) <= p.Current {
				return
			}

			p.Current = int64(n)

			report(p)
		},
	}
}
