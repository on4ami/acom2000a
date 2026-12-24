//go:build windows

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestSecret(t *testing.T) {
	f := filepath.Join(t.TempDir(), "s")
	if err := saveSecret(f, "geheim é"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(f); bytes.Contains(b, []byte("geheim")) {
		t.Fatal("niet versleuteld")
	}
	if s := loadSecret(f); s != "geheim é" {
		t.Fatalf("gelezen: %q", s)
	}
}
