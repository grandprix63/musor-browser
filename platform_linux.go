package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

const engineName = "firefox"

func session(root string) (*os.File, error) {
	f, e := os.OpenFile(filepath.Join(root, "session.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	if e := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		f.Close()
		return nil, e
	}
	return f, nil
}
func alert(t, s string) {
	if exec.Command("notify-send", "-a", "Musor Browser", t, s).Run() != nil {
		_ = exec.Command("zenity", "--warning", "--no-markup", "--title", t, "--text", s).Run()
	}
}
