package fsops

import (
	"errors"
	"golang.org/x/sys/windows"
	"io/fs"
)

func retryableRename(err error) bool {
	return errors.Is(err, fs.ErrPermission) || errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_LOCK_VIOLATION)
}
