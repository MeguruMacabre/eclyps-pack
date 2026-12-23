package appdata

import "golang.org/x/sys/windows"

func ReportError(err error) {
	title, _ := windows.UTF16PtrFromString("ECLYPS")
	message, e := windows.UTF16PtrFromString(err.Error())
	if e == nil {
		_, _ = windows.MessageBox(0, message, title, windows.MB_OK|windows.MB_ICONERROR)
	}
}
