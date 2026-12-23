//go:build !windows

package fsops

func retryableRename(err error) bool { return false }
