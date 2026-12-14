package updaterkit

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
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

// bridge runs the window's requests (in the background) and sends it events.
type bridge struct {
	u        *Updater
	emit     func(kind string, data any)
	delegate func(Receipt) bool // true: the update service applies it (Windows rights)
	logs     func()
	lang     string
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
		b.emit("info", map[string]string{"lang": b.lang})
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
