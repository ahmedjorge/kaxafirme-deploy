package native

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestApplicationInstallReinstallAndUninstall(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux user installation")
	}
	h := t.TempDir()
	t.Setenv("HOME", h)
	s := Spec{Project: "demo", Target: "app", Version: "1", Mode: "application"}
	if e := Install(s, []byte("first"), false, ""); e != nil {
		t.Fatal(e)
	}
	if e := Install(s, []byte("second"), false, ""); e == nil {
		t.Fatal("overwrote existing install")
	}
	if e := Install(s, []byte("second"), true, "service"); e == nil {
		t.Fatal("overrode fixed mode")
	}
	if e := Install(s, []byte("second"), true, ""); e != nil {
		t.Fatal(e)
	}
	launcher := filepath.Join(h, ".local/share/applications/kxf-demo-app.desktop")
	b, e := os.ReadFile(launcher)
	if e != nil || !strings.Contains(string(b), "Exec=") {
		t.Fatal(string(b), e)
	}
	dir, e := root(s)
	if e != nil {
		t.Fatal(e)
	}
	b, e = os.ReadFile(filepath.Join(dir, "kxf-demo-app"))
	if e != nil || string(b) != "second" {
		t.Fatal(string(b), e)
	}
	if e = Uninstall(s); e != nil {
		t.Fatal(e)
	}
	if Exists(s) {
		t.Fatal("receipt survived uninstall")
	}
	if _, e = os.Stat(launcher); !os.IsNotExist(e) {
		t.Fatal("launcher survived uninstall")
	}
	if e = Uninstall(s); e != nil {
		t.Fatal("uninstall not idempotent", e)
	}
}

func TestWindowsCommandLineQuoting(t *testing.T) {
	cases := map[string]string{`C:\Program Files\App\app.exe`: `"C:\Program Files\App\app.exe"`, `a"b`: `"a\"b"`, `C:\dir\`: `"C:\dir\\"`}
	for input, want := range cases {
		if got := winquote(input); got != want {
			t.Fatalf("%q: got %q, want %q", input, got, want)
		}
	}
}

func TestFlexibleServiceAndApplicationLifecycle(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux service fixture")
	}
	h, tools := t.TempDir(), t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("PATH", tools+string(os.PathListSeparator)+os.Getenv("PATH"))
	if e := os.WriteFile(filepath.Join(tools, "systemctl"), []byte("#!/bin/sh\nexit 0\n"), 0755); e != nil {
		t.Fatal(e)
	}
	s := Spec{Project: "demo", Target: "server", Mode: "application", Flexible: true, ServiceArgs: []string{"--headless", "a%b", "a\"b"}}
	if e := Install(s, []byte("binary"), false, "both"); e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(h, ".config/systemd/user/kxf-demo-server.service")
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(string(b), `"a%%b"`) || !strings.Contains(string(b), `"a\"b"`) {
		t.Fatal(string(b))
	}
	if e = Uninstall(s); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("unit survived uninstall")
	}
}

func TestDisplayFileIsReadable(t *testing.T) {
	if got := displayFile(Spec{Project: "flowcore", Target: "flowcore-agentic", Title: "FlowCore Agentic"}, ""); got != "FlowCore Agentic" {
		t.Fatal(got)
	}
	if got := displayFile(Spec{Project: "p", Target: "t", Title: `A/B: "x"?`}, ""); got != "AB x" {
		t.Fatal(got)
	}
	if got := displayFile(Spec{Project: "p", Target: "t", Title: " ... "}, ""); got != "kxf-p-t" {
		t.Fatal(got)
	}
}
