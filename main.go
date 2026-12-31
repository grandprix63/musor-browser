// Musor per-user launcher and installer. The upstream binary is never modified.
package main

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func read(p string) string            { b, _ := os.ReadFile(p); return strings.TrimSpace(string(b)) }
func version(root, sub string) string { return read(filepath.Join(root, sub, "musor-version")) }
func stage(root, ver string, progress func(string)) error {
	tmp, e := os.MkdirTemp(root, ".building-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	archive := filepath.Join(tmp, "download")
	if e := download(archive, ver, runtime.GOOS, progress); e != nil {
		return e
	}
	progress("Signature and checksum verified. Tux is unpacking the penguin-sized bits...")
	app := filepath.Join(tmp, "engine")
	if e := extract(archive, app, runtime.GOOS); e != nil {
		return e
	}
	if _, e = os.Stat(filepath.Join(app, engineName)); e != nil {
		return e
	}
	progress("Weston subbed off the sponsored feed. Tux is stitching the kit...")
	if e = skin(app); e != nil {
		return fmt.Errorf("engine %s needs a compatible Musor build: %w", ver, e)
	}
	if e = configure(app, root); e != nil {
		return e
	}
	if e = put(filepath.Join(app, "musor-version"), []byte(ver)); e != nil {
		return e
	}
	return os.Rename(app, filepath.Join(root, "pending"))
}

// Called only while the launcher owns the session lock, before starting Gecko.
func activate(root string) error {
	pending := filepath.Join(root, "pending")
	active := filepath.Join(root, "engine")
	backup := filepath.Join(root, "previous")
	if _, e := os.Stat(active); os.IsNotExist(e) && version(root, "previous") != "" {
		if e = os.Rename(backup, active); e != nil {
			return e
		}
	}
	v := version(root, "pending")
	if v == "" {
		return nil
	}
	if !versionRE.MatchString(v) || newer(minimum, v) || newer(version(root, "engine"), v) {
		return errors.New("unexpected staged version")
	}
	exists := version(root, "engine") != ""
	if exists {
		if e := os.RemoveAll(backup); e != nil {
			return e
		}
		if e := os.Rename(active, backup); e != nil {
			return e
		}
	}
	if e := os.Rename(pending, active); e != nil {
		if exists {
			_ = os.Rename(backup, active)
		}
		return e
	}
	if exists {
		_ = os.RemoveAll(backup)
	}
	return nil
}
func extras(root string) error {
	for n, p := range map[string]string{"ublock.xpi": "ublock.xpi", "Musor.ico": "icons/Musor.ico", "Musor.png": "icons/256.png"} {
		if e := put(filepath.Join(root, n), asset(p)); e != nil {
			return e
		}
	}
	files, _ := resources.ReadDir("notices")
	for _, f := range files {
		if e := put(filepath.Join(root, "notices", f.Name()), asset("notices/"+f.Name())); e != nil {
			return e
		}
	}
	return nil
}
func report(msg string) { fmt.Println(msg) }
func update(root string, install bool) error {
	log := filepath.Join(root, "update.log")
	progress := func(s string) {
		if install {
			report(s)
		}
		_ = put(log, []byte(time.Now().Format(time.RFC3339)+"  "+s+"\n"))
	}
	progress("Checking the latest stable release and its signature...")
	v, e := latest()
	if e != nil {
		return e
	}
	if newer(version(root, "engine"), v) {
		return errors.New("the available release is older than the installed one")
	}
	if install || newer(v, version(root, "engine")) {
		if err := stage(root, v, progress); err != nil {
			return err
		}
		if install {
			if err := extras(root); err != nil {
				return err
			}
			if err := activate(root); err != nil {
				return err
			}
			progress("The Rebellious Gang is in. The sponsors can buy their own tickets.")
		} else {
			progress("Engine " + v + " verified. Ready for your next launch.")
		}
	} else {
		progress("Engine " + v + " is current.")
	}
	return put(filepath.Join(root, "checked"), []byte(v))
}
func autoupdate(root string) {
	stamp := filepath.Join(root, "checked")
	f, e := os.Stat(stamp)
	if e == nil && time.Since(f.ModTime()) >= 0 && time.Since(f.ModTime()) < 24*time.Hour {
		return
	}
	if err := update(root, false); err != nil {
		msg := "Could not update the engine. " + err.Error()
		_ = put(filepath.Join(root, "update.log"), []byte(time.Now().Format(time.RFC3339)+"  "+msg))
		if e != nil || time.Since(f.ModTime()) >= 7*24*time.Hour || strings.Contains(msg, "compatible Musor") {
			alert("Update needed", msg+"\nUse an up-to-date browser until this is resolved.")
		}
	}
}
func install(root string) error {
	if !filepath.IsAbs(root) || filepath.Base(root) != "MusorBrowser" {
		return errors.New("expected a dedicated MusorBrowser installation directory")
	}
	if e := os.MkdirAll(root, 0700); e != nil {
		return e
	}
	if _, e := os.Stat(filepath.Join(root, ".musor")); e != nil {
		entries, err := os.ReadDir(root)
		if err != nil {
			return err
		}
		if len(entries) > 0 {
			return errors.New("refusing to overwrite an unrelated folder")
		}
		if e := put(filepath.Join(root, ".musor"), []byte("Musor Browser 1\n")); e != nil {
			return e
		}
	}
	lock, e := session(root)
	if e != nil {
		return fmt.Errorf("close Musor before installing: %w", e)
	}
	defer lock.Close()
	if e := activate(root); e != nil {
		return e
	}
	return update(root, true)
}
func launch(root string, args []string) error {
	if read(filepath.Join(root, ".musor")) != "Musor Browser 1" {
		return errors.New("run the Musor installer first")
	}
	profile, e := os.UserConfigDir()
	if e != nil {
		return e
	}
	profile = filepath.Join(profile, "MusorBrowser", "Profile")
	if e := os.MkdirAll(profile, 0700); e != nil {
		return e
	}
	lock, e := session(root)
	owner := e == nil
	if owner {
		defer lock.Close()
		if e := activate(root); e != nil {
			return e
		}
	}
	if len(args) == 1 && args[0] == "--update" {
		if !owner {
			return errors.New("close Musor first")
		}
		if e := update(root, false); e != nil {
			return e
		}
		return activate(root)
	}
	options := []string{"-profile", profile}
	// A same-engine upgrade can otherwise reuse cached JavaScript from a previous build.
	refresh := owner && read(filepath.Join(root, "skin-version")) != "1.4"
	if refresh {
		options = append(options, "-purgecaches")
	}
	if runtime.GOOS == "linux" {
		options = append(options, "--class", "MusorBrowser")
	}
	// Display the actual setup surface on an ordinary first launch, even
	// when a previous profile has a different homepage or restores tabs.
	if refresh && len(args) == 0 {
		options = append(options, "-url", "about:newtab")
	}
	for _, a := range args {
		if a == "--private" {
			options = append(options, "-private-window")
			continue
		}
		u, e := url.Parse(a)
		if e != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return errors.New("only web links are accepted")
		}
		options = append(options, "-url", a)
	}
	exe := filepath.Join(root, "engine", engineName)
	cmd := exec.Command(exe, options...)
	cmd.Dir = filepath.Dir(exe)
	cmd.Env = append(os.Environ(), "MOZ_APP_REMOTINGNAME=musor", "MOZ_CRASHREPORTER_DISABLE=1")
	if err := cmd.Start(); err != nil {
		return err
	}
	if owner {
		if refresh {
			_ = put(filepath.Join(root, "skin-version"), []byte("1.4"))
		}
		done := make(chan struct{})
		go func() { defer close(done); autoupdate(root) }()
		e = cmd.Wait()
		<-done
	} else {
		e = cmd.Wait()
	}
	return e
}

var setupCaptain string

func run() error {
	if (len(os.Args) == 3 || len(os.Args) == 4) && os.Args[1] == "--install" {
		if len(os.Args) == 4 {
			switch os.Args[3] {
			case "0", "1", "2":
				setupCaptain = os.Args[3]
			case "keep", "":
			default:
				return errors.New("invalid setup selection")
			}
		}
		return install(filepath.Clean(os.Args[2]))
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	return launch(filepath.Dir(exe), os.Args[1:])
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, "Musor:", e)
		if len(os.Args) < 2 || os.Args[1] != "--install" {
			alert("Musor Browser", e.Error())
		}
		os.Exit(1)
	}
}
