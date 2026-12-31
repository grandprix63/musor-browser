package main

import (
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
)

const engineName = "firefox.exe"

func session(root string) (*os.File, error) {
	f, e := os.OpenFile(filepath.Join(root, "session.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	if e := windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{}); e != nil {
		f.Close()
		return nil, e
	}
	return f, nil
}
func alert(t, s string) {
	title, _ := windows.UTF16PtrFromString(t)
	message, _ := windows.UTF16PtrFromString(s)
	_, _ = windows.MessageBox(0, message, title, windows.MB_ICONWARNING)
}
