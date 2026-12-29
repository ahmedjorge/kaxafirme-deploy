package native

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscardLeftoversRemovesTheFolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "app")
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"app.exe.old", filepath.Join("sub", "data")} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := discardLeftovers(dir, deleteAtRestart); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("folder left: %v", err)
	}
	if err := discardLeftovers(dir, deleteAtRestart); err != nil {
		t.Fatalf("missing folder: %v", err)
	}
}
