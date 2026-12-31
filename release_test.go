package main

import (
	"archive/zip"
	"crypto/sha512"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	if !newer("162.0.10", "162.0.9") || newer("162.0", "162.0.1") || newer("../test", "") || newer("162.0.2", "162.0.2") {
		t.Fail()
	}
}
func TestManifestAndPackage(t *testing.T) {
	dir := os.Getenv("MUSOR_FIXTURES")
	if dir == "" {
		t.SkipNow()
	}
	read := func(p string) []byte {
		b, e := os.ReadFile(filepath.Join(dir, p))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	for _, platform := range []string{"windows", "linux"} {
		t.Run(platform, func(t *testing.T) {
			name := packageName(minimum, platform)
			hash, e := checkManifest(read("sums"), read("sums.asc"), name)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = checkManifest(append(read("sums"), ' '), read("sums.asc"), name); e == nil {
				t.Fatal("accepted altered manifest")
			}
			file := "get1"
			if platform == "windows" {
				file = "win.exe"
			}
			path := filepath.Join(dir, file)
			f, e := os.Open(path)
			if e != nil {
				t.Fatal(e)
			}
			h := sha512.New()
			_, e = io.Copy(h, f)
			f.Close()
			if e != nil || fmt.Sprintf("%x", h.Sum(nil)) != hash {
				t.Fatal("bad engine")
			}
			root := t.TempDir()
			app := filepath.Join(root, "app")
			if e = extract(path, app, platform); e != nil {
				t.Fatal(e)
			}
			if e = skin(app); e != nil {
				t.Fatal(e)
			}
			if e = configure(app, root); e != nil {
				t.Fatal(e)
			}
			for _, p := range []string{"omni.ja", "browser/omni.ja"} {
				z, e := zip.OpenReader(filepath.Join(app, p))
				if e != nil {
					t.Fatal(e)
				}
				for _, f := range z.File {
					if strings.HasSuffix(f.Name, ".mjs") || strings.HasSuffix(f.Name, ".html") {
						r, e := f.Open()
						if e != nil {
							t.Fatal(e)
						}
						_, e = io.Copy(io.Discard, r)
						r.Close()
						if e != nil {
							t.Fatal(e)
						}
					}
				}
				z.Close()
			}
		})
	}
}
func TestNetwork(t *testing.T) {
	if os.Getenv("MUSOR_NETWORK") == "" {
		t.SkipNow()
	}
	v, e := latest()
	if e != nil {
		t.Fatal(e)
	}
	t.Log(v)
}
