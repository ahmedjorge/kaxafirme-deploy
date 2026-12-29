package native

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestRemoveKeepsDataUnlessPurged(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linux layout")
	}
	t.Setenv("HOME", t.TempDir())
	s := Spec{Project: "p", Target: "t", Version: "1.0.0", Mode: "application"}
	install := func() (string, string) {
		dir, e := root(s)
		if e != nil {
			t.Fatal(e)
		}
		data := filepath.Join(DataRoots(s)[0], "data", "db")
		for _, f := range []string{filepath.Join(dir, id(s)), filepath.Join(dir, "written-beside.db"), data} {
			if e = write(f, []byte("x"), 0600); e != nil {
				t.Fatal(e)
			}
		}
		if e = write(filepath.Join(dir, "kxf-install.json"), []byte(`{"Spec":{"Project":"p","Target":"t"},"Binary":"`+filepath.Join(dir, id(s))+`"}`), 0600); e != nil {
			t.Fatal(e)
		}
		if inside(data, dir) {
			t.Fatal("data inside the installation folder")
		}
		return dir, data
	}
	dir, data := install()
	if e := Remove(s, false); e != nil {
		t.Fatal(e)
	}
	for _, f := range []string{data, filepath.Join(DataRoots(s)[0], "data", "recovered", "written-beside.db")} {
		if _, e := os.Stat(f); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := os.Stat(dir); !os.IsNotExist(e) {
		t.Fatal("installation folder kept")
	}
	install()
	if e := Remove(s, true); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(DataRoots(s)[0]); !os.IsNotExist(e) {
		t.Fatal("data kept after purge")
	}
}
