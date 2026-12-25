package envui

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

// The window is drawn by the web engine of the system, so kxf stays a single static binary: WebView2 on Windows, and
// on Linux and macOS a short script for the runtime that the desktop already has (GTK + WebKitGTK through Python or
// GJS, Cocoa + WKWebView through osascript).
var (
	//go:embed window/gtk.py
	gtkPython string
	//go:embed window/gtk.js
	gtkGJS string
	//go:embed window/cocoa.js
	cocoa string
)

// openTimeout is how long a window has to load the page before the next kind of window is tried.
const openTimeout = 20 * time.Second

// open shows the page and returns when it is closed.
func (s *server) open(ctx context.Context, browser bool, out io.Writer, t text) error {
	fmt.Fprintln(out, t("A abrir a janela… (Ctrl+C para cancelar)", "Opening the window… (Ctrl+C to cancel)"))
	if !browser {
		temp, err := os.MkdirTemp("", "kxf-env-")
		if err != nil {
			return err
		}
		defer removeProfile(temp)
		icon := filepath.Join(temp, "icon.svg")
		if data, err := uiFiles.ReadFile("ui/icon.svg"); err == nil {
			_ = os.WriteFile(icon, data, 0o600)
		}
		if s.systemWindow(ctx) {
			return nil
		}
		for _, args := range windowCommands(temp, s.launchURL()) {
			if s.show(ctx, args, icon) {
				return nil
			}
		}
		fmt.Fprintln(out, t("Não há um motor de janelas disponível: a abrir no navegador.", "No window engine is available: opening the browser."))
	}
	if err := openBrowser(s.launchURL()); err != nil {
		fmt.Fprintln(out, t("Abra este endereço no navegador:", "Open this address in the browser:"), s.launchURL())
	}
	s.waitPage(ctx)
	return nil
}

// removeProfile deletes the temporary folder. The helper processes of a browser may still write to its profile, and
// bring it back, for a moment after the window is gone.
func removeProfile(dir string) {
	for range 15 {
		_ = os.RemoveAll(dir)
		time.Sleep(150 * time.Millisecond)
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			return
		}
	}
}

// windowCommands are the programs that can show the page in a window of its own, best first.
func windowCommands(temp, url string) [][]string {
	var list [][]string
	add := func(program string, args ...string) {
		if path, err := exec.LookPath(program); err == nil {
			list = append(list, append([]string{path}, args...))
		}
	}
	switch runtime.GOOS {
	case "darwin":
		add("osascript", "-l", "JavaScript", "-e", cocoa)
	case "windows":
	default:
		if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			return nil
		}
		// The distribution's Python has the GTK bindings; another one first in PATH usually has not.
		add("/usr/bin/python3", "-I", "-c", gtkPython)
		add("gjs", "-c", gtkGJS)
	}
	browsers := []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge", "brave-browser"}
	switch runtime.GOOS {
	case "darwin":
		browsers = []string{"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", "/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge"}
	case "windows":
		browsers = nil
		for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
			browsers = append(browsers, filepath.Join(base, `Microsoft\Edge\Application\msedge.exe`), filepath.Join(base, `Google\Chrome\Application\chrome.exe`))
		}
	}
	for _, program := range browsers {
		// Its own profile keeps the process alive until the window is closed.
		add(program, "--app="+url, "--user-data-dir="+filepath.Join(temp, "profile"), "--window-size=1100,820", "--no-first-run", "--no-default-browser-check")
	}
	return list
}

// show runs a window program until it or the page closes. False: the page never opened, try another program.
func (s *server) show(ctx context.Context, args []string, icon string) bool {
	run, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(run, args[0], args[1:]...)
	cmd.Env = append(os.Environ(), "KXF_ENV_URL="+s.launchURL(), "KXF_ENV_ICON="+icon)
	if runtime.GOOS != "windows" { // which has no gentler way to end a process
		cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	}
	cmd.WaitDelay = 2 * time.Second
	if cmd.Start() != nil {
		return false
	}
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()
	defer func() { cancel(); <-exited }()
	select {
	case <-s.opened:
	case <-ctx.Done():
		return true
	case <-exited:
		return s.wasOpened()
	case <-time.After(openTimeout):
		return s.wasOpened()
	}
	select {
	case <-exited:
	case <-s.done:
	case <-ctx.Done():
	}
	return true
}

func (s *server) wasOpened() bool {
	select {
	case <-s.opened:
		return true
	default:
		return false
	}
}

func openBrowser(url string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", url).Run()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Run()
	}
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return errors.New("no display")
	}
	return exec.Command("xdg-open", url).Run()
}
