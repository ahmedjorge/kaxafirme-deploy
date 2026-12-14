package project

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUnifiedManifestPrecedenceAndAmbiguity(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "promote.yml"), []byte("legacy"), 0644)
	os.WriteFile(filepath.Join(d, "kaxf.yml"), []byte("new"), 0644)
	p, e := File(d)
	if e != nil || filepath.Base(p) != "kaxf.yml" {
		t.Fatal(p, e)
	}
	os.WriteFile(filepath.Join(d, "kxf.yaml"), []byte("ambiguous"), 0644)
	if _, e = File(d); e == nil {
		t.Fatal("accepted two manifests")
	}
}
