package settings

import "fmt"

type GarbageCollector string

const (
	G1GC GarbageCollector = "g1"
	ZGC  GarbageCollector = "zgc"
)

func (gc GarbageCollector) JVMArgs() ([]string, error) {
	switch gc {
	case G1GC:
		return []string{
			"-XX:+UseG1GC",
		}, nil

	case ZGC:
		return []string{
			"-XX:+UseZGC",
			"-XX:+ZGenerational",
		}, nil

	default:
		return nil, fmt.Errorf("unsupported garbage collector: %s", gc)
	}
}
