package settings

import "github.com/shirou/gopsutil/v4/mem"

const GiB uint64 = 1024 * 1024 * 1024

func TotalMemory() (uint64, error) {
	memory, err := mem.VirtualMemory()
	if err != nil {
		return 0, err
	}

	return memory.Total, nil
}

func DefaultRAM(total uint64) int {
	switch {
	case total >= 24*GiB:
		return 16

	case total >= 12*GiB:
		return 8

	case total >= 6*GiB:
		return 4

	default:
		return 2
	}
}
