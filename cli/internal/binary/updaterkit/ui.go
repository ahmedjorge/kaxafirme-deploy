package updaterkit

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strings"
	"time"
)

//go:embed ui/index.html
var uiPage string

//go:embed ui/kxf.png
var uiLogo []byte

// page is the window document with its logo inlined (it is loaded without a base URL).
func page() string {
	return strings.ReplaceAll(uiPage, `src="kxf.png"`, `src="data:image/png;base64,`+base64.StdEncoding.EncodeToString(uiLogo)+`"`)
}

// openRemove: the window opens with the «Uninstall KXF Updater» choice (ui --remove).
var openRemove bool

// bridge runs the window's requests (in the background) and sends it events.
type bridge struct {
	u        *Updater
	emit     func(kind string, data any)
	delegate func(Receipt) bool // true: the update service applies it (Windows rights)
	logs     func()
	lang     string
	pending  bool   // the «new versions» view (on-demand updates)
	close    func() // closes the window
}

type request struct {
	Cmd string `json:"cmd"`
	ID  string `json:"id"`
}

func (b *bridge) handle(raw string) {
	var r request
	if json.Unmarshal([]byte(raw), &r) != nil {
		return
	}
	go b.run(r)
}

func (b *bridge) run(r request) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	switch r.Cmd {
	case "init":
		view := "apps"
		if b.pending {
			view = "pending"
			waiting := map[string]string{}
			for _, r := range b.u.Pending() {
				waiting[r.ID()] = b.u.LoadState(r.ID()).Version
			}
			b.emit("info", map[string]any{"lang": b.lang, "view": view, "waiting": waiting})
			b.emit("apps", map[string]any{"apps": b.u.Inventory(ctx, false), "online": true})
			return
		}
		b.emit("info", map[string]any{"lang": b.lang, "view": view, "remove": openRemove})
		b.emit("apps", map[string]any{"apps": b.u.Inventory(ctx, false), "online": false})
		fallthrough
	case "check":
		b.emit("apps", map[string]any{"apps": b.u.Inventory(ctx, true), "online": true})
	case "update":
		before := b.version(r.ID)
		err := b.u.UpdateNow(ctx, r.ID, b.delegate)
		if errors.Is(err, errDelegated) {
			b.emit("queued", map[string]string{"id": r.ID})
			err = b.wait(ctx, r.ID, before)
		}
		if err != nil {
			b.emit("failed", map[string]string{"id": r.ID, "error": err.Error()})
			return
		}
		b.emit("updated", map[string]string{"id": r.ID, "version": b.version(r.ID)})
	case "decline":
		_ = b.u.Decline(r.ID)
		b.emit("declined", map[string]string{"id": r.ID})
	case "remove-updater":
		// The removal runs in its own process (it asks for administrator rights and deletes this
		// program); the window closes.
		flag := "--updater-only"
		if r.ID == "apps" {
			flag = "--apps"
		}
		if self, err := os.Executable(); err == nil {
			if err = startDetached(self, []string{"uninstall-updater", flag, "--yes"}); err != nil {
				b.emit("failed", map[string]string{"id": "", "error": err.Error()})
				return
			}
		}
		if b.close != nil {
			b.close()
		}
	case "close":
		if b.close != nil {
			b.close()
		}
	case "logs":
		if b.logs != nil {
			b.logs()
		}
	case "open", "stop-app", "restart-app", "start-service", "stop-service", "restart-service", "app-logs", "folder", "uninstall":
		action := r.Cmd
		if action == "app-logs" {
			action = "logs"
		}
		if err := b.u.Control(r.ID, action); err != nil {
			b.emit("failed", map[string]string{"id": r.ID, "error": err.Error()})
		} else {
			b.emit("done", map[string]string{"id": r.ID, "action": r.Cmd})
		}
		// Show the new state (services and programs take a moment to change).
		for _, d := range []time.Duration{1500 * time.Millisecond, 4 * time.Second} {
			time.Sleep(d)
			b.emit("apps", map[string]any{"apps": b.u.Inventory(ctx, false), "online": false, "refresh": true})
		}
	}
}

func (b *bridge) version(id string) string {
	for _, r := range b.u.Sys.Receipts() {
		if r.ID() == id {
			return r.Spec.Version
		}
	}
	return ""
}

// wait follows an update applied by the service until the installed version changes.
func (b *bridge) wait(ctx context.Context, id, before string) error {
	for {
		select {
		case <-ctx.Done():
			return errors.New(text("service-timeout"))
		case <-time.After(3 * time.Second):
		}
		if v := b.version(id); v != before {
			return nil
		}
	}
}

func uiLanguage(system string) string {
	l := os.Getenv("KXF_LANG")
	if l == "" {
		l = system
	}
	if strings.HasPrefix(strings.ToLower(l), "en") {
		return "en"
	}
	return "pt"
}

func jsString(s string) string { b, _ := json.Marshal(s); return string(b) }

func jsJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "null"
	}
	return string(b)
}

// openWindow opens the KXF Updater window (a separate process).
func openWindow() { openView("ui") }

// openPending opens the window in its «new versions» view: the on-demand updates waiting for
// the user, who installs them now or later.
func openPending() { openView("ui", "--pending") }

func openView(args ...string) {
	self, err := os.Executable()
	if err != nil {
		return
	}
	cmd := exec.Command(self, args...)
	detachProcess(cmd)
	_ = cmd.Start()
}
