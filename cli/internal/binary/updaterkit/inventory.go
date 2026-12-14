package updaterkit

import (
	"context"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// App is one KXF installation as the KXF Updater window shows it.
type App struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	Project        string `json:"project"`
	Version        string `json:"version"`
	Mode           string `json:"mode"` // application, service, both
	Running        bool   `json:"running"`
	HasService     bool   `json:"hasService"`
	ServiceRunning bool   `json:"serviceRunning"`
	Icon           string `json:"icon,omitempty"` // data URL
	Updates        bool   `json:"updates"`        // installed with a release repository
	Latest         string `json:"latest,omitempty"`
	Policy         string `json:"policy,omitempty"`
	Urgency        string `json:"urgency,omitempty"`
	Available      bool   `json:"available"`
	Status         string `json:"status,omitempty"` // updater state (staged, pending-approval, …)
	Error          string `json:"error,omitempty"`
	// ErrorCode is "not-published" when the repository has no release with updates yet.
	ErrorCode    string `json:"errorCode,omitempty"`
	CanUninstall bool   `json:"canUninstall"`
	HasLog       bool   `json:"hasLog"`
}

// serviceQuery is implemented by systems that can read the state of a service.
type serviceQuery interface {
	ServiceRunning(name string) bool
}

// iconExtractor returns the icon of an executable as a data URL (Windows).
type iconExtractor interface {
	ExeIcon(binary string) string
}

// controller runs the administrative actions of the KXF Updater window.
type controller interface {
	// Control: open, stop-app, restart-app, start-service, stop-service, restart-service,
	// logs, folder, uninstall.
	Control(r Receipt, action string) error
	LogPath(r Receipt) string
}

// Control runs an administrative action on one installation.
func (u *Updater) Control(id, action string) error {
	c, ok := u.Sys.(controller)
	if !ok {
		return errors.New("not supported on this system")
	}
	for _, r := range u.Sys.Receipts() {
		if r.ID() == id {
			return c.Control(r, action)
		}
	}
	return errors.New("installation not found: " + id)
}

const triggerName = "check-now"

// Trigger asks the updater service for a check now (the window's «Update» on Windows).
func (u *Updater) Trigger() error {
	if err := os.MkdirAll(u.ApprovalDir, 0o777); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(u.ApprovalDir, triggerName), nil, 0o666)
}

func (u *Updater) takeTrigger() bool {
	if u.ApprovalDir == "" {
		return false
	}
	p := filepath.Join(u.ApprovalDir, triggerName)
	if _, err := os.Stat(p); err != nil {
		return false
	}
	_ = os.Remove(p)
	return true
}

// Inventory lists the installations; online also reads each release manifest.
func (u *Updater) Inventory(ctx context.Context, online bool) []App {
	manifests := map[string]Manifest{}
	failures := map[string]error{}
	var out []App
	for _, r := range u.Sys.Receipts() {
		a := App{ID: r.ID(), Title: r.title(), Project: r.Spec.Project, Version: r.Spec.Version, Mode: r.Spec.Mode, HasService: r.Service != ""}
		if a.Mode == "" {
			a.Mode = "application"
		}
		a.Running = u.Sys.Running(r.Binary)
		if q, ok := u.Sys.(serviceQuery); ok && a.HasService {
			a.ServiceRunning = q.ServiceRunning(r.Service)
		}
		a.Icon = iconURL(r)
		if a.Icon == "" {
			if x, ok := u.Sys.(iconExtractor); ok {
				a.Icon = x.ExeIcon(r.Binary)
			}
		}
		a.CanUninstall = r.Uninstaller != ""
		if c, ok := u.Sys.(controller); ok {
			a.HasLog = c.LogPath(r) != ""
		}
		a.Updates = r.Spec.Repository != "" && r.Spec.RootSHA256 != ""
		st := u.LoadState(a.ID)
		if st.Version != "" && Newer(st.Version, r.Spec.Version) {
			a.Status, a.Latest, a.Policy, a.Available = st.Status, st.Version, st.Policy, true
		}
		if online && a.Updates {
			key := r.Spec.Repository + "|" + r.Spec.RootSHA256
			m, ok := manifests[key]
			if !ok && failures[key] == nil {
				var err error
				if m, err = u.manifest(ctx, r.Spec.Repository, r.Spec.RootSHA256); err != nil {
					failures[key] = err
				} else {
					manifests[key], ok = m, true
				}
			}
			if err := failures[key]; err != nil {
				a.Error = err.Error()
				if errors.Is(err, ErrNotPublished) {
					a.ErrorCode = "not-published"
				}
			} else if t, found := m.Targets[r.Spec.Target]; found {
				a.Latest, a.Policy, a.Urgency = m.Version, Effective(t), t.Urgency
				a.Available = Newer(m.Version, r.Spec.Version)
				if _, has := t.Platforms[u.Sys.Platform()]; !has && a.Available {
					a.Available, a.Error = false, "no artifact for "+u.Sys.Platform()
				}
			} else {
				a.Latest = r.Spec.Version
			}
		}
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Title) < strings.ToLower(out[j].Title) })
	return out
}

// errDelegated means the update was handed to the updater service (it needs its rights).
var errDelegated = errors.New("delegated to the updater service")

// UpdateNow installs the latest release of one installation, approved by the user. When
// delegate is true (Windows: a service, or files of the system) the updater service applies it.
func (u *Updater) UpdateNow(ctx context.Context, id string, delegate func(Receipt) bool) error {
	for _, r := range u.Sys.Receipts() {
		if r.ID() != id {
			continue
		}
		m, err := u.manifest(ctx, r.Spec.Repository, r.Spec.RootSHA256)
		if err != nil {
			return err
		}
		t, ok := m.Targets[r.Spec.Target]
		if !ok || !Newer(m.Version, r.Spec.Version) {
			return nil
		}
		if err = u.Approve(id, m.Version); err != nil {
			return err
		}
		if delegate != nil && delegate(r) {
			if err = u.Trigger(); err != nil {
				return err
			}
			return errDelegated
		}
		return u.handle(ctx, r, m, t)
	}
	return errors.New("installation not found: " + id)
}

func iconURL(r Receipt) string {
	if r.Icon == "" {
		return ""
	}
	b, err := os.ReadFile(r.Icon)
	if err != nil || len(b) > 2<<20 {
		return ""
	}
	kind := "image/png"
	switch strings.ToLower(filepath.Ext(r.Icon)) {
	case ".ico":
		kind = "image/x-icon"
	case ".svg":
		kind = "image/svg+xml"
	case ".icns":
		return ""
	}
	return "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(b)
}
