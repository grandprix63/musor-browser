package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLocalTheme(t *testing.T) {
	root := os.Getenv("MUSOR_TEST_ROOT")
	if root == "" {
		t.SkipNow()
	}
	if err := put(filepath.Join(root, "ublock.xpi"), asset("ublock.xpi")); err != nil {
		t.Fatal(err)
	}
	app := filepath.Join(root, "app")
	if err := skin(app); err != nil {
		t.Fatal(err)
	}
	if err := configure(app, root); err != nil {
		t.Fatal(err)
	}
}
