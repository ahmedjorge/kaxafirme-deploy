package updaterkit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Receipt is the part of an installation receipt (kxf-install.json) the updater uses.
type Receipt struct {
	Spec struct {
		Project, Target, Version, Mode string
		Repository, RootSHA256, Title  string
		Channel                        string `json:",omitempty"`
	}
	Binary, Launcher, Service string
	Icon                      string `json:",omitempty"`
	Uninstaller               string `json:",omitempty"`
	// Entry is the KXF Launcher that every entry of the installation starts (empty before it).
	Entry string `json:",omitempty"`
	// File is the receipt's path (not part of the JSON).
	File string `json:"-"`
}

// ID identifies the installation, as the installer does (kxf-<project>-<target>).
func (r Receipt) ID() string { return "kxf-" + r.Spec.Project + "-" + r.Spec.Target }

func (r Receipt) title() string {
	if r.Spec.Title != "" {
		return r.Spec.Title
	}
	return r.Spec.Project + " " + r.Spec.Target
}

// ErrNotPublished: the repository has no release with kxf-update.json (or is private).
var ErrNotPublished = errors.New("no published release with automatic updates")

// System is what the updater needs from the operating system.
type System interface {
	Receipts() []Receipt
	Platform() string
	StopService(name string) error
	StartService(name string) error
	// Running reports whether the application binary is running; Restart stops and starts it.
	Running(binary string) bool
	Restart(binary string) error
	// Ask shows a yes/no question to the logged-in user; ok is false when nobody answered.
	Ask(title, text string) (yes, ok bool)
	Notify(title, text string)
}

// State is the update status of one installation, kept in StateDir/<id>/state.json.
type State struct {
	Version string    `json:"version"`
	Policy  string    `json:"policy"`
	Staged  string    `json:"staged,omitempty"`
	Status  string    `json:"status"` // staged, pending-approval, approved, declined, applied, restart
	Binary  string    `json:"binary"`
	Title   string    `json:"title"`
	Changed time.Time `json:"changed"`
}

// Updater checks and applies updates. Approvals are written by the session agent (Windows)
// to ApprovalDir/<id>.<version> files.
type Updater struct {
	Sys         System
	Base        string // https://github.com
	StateDir    string
	ApprovalDir string
	HTTP        *http.Client
	Log         io.Writer
	Now         func() time.Time
	// Interactive is true when this process runs in the user's session and may ask the user
	// and restart applications (always on Linux/macOS; the session agent on Windows).
	Interactive bool
	// Offer, when set, shows the on-demand updates (user-decide) in one window instead of a
	// question per application: the KXF Updater window in its «new versions» view.
	Offer   func()
	offered map[string]bool
	fresh   bool
	// announced: versions this session agent already restarted and announced (id.version).
	announced map[string]bool
}

func (u *Updater) logf(format string, args ...any) {
	if u.Log != nil {
		fmt.Fprintf(u.Log, "%s kxf-updater: %s\n", u.Now().Format(time.RFC3339), fmt.Sprintf(format, args...))
	}
}

func (u *Updater) get(ctx context.Context, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "kxf-updater")
	res, err := u.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		if res.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("%w: %s", ErrNotPublished, url)
		}
		return nil, fmt.Errorf("%s: HTTP %d", url, res.StatusCode)
	}
	return io.ReadAll(io.LimitReader(res.Body, limit))
}

// manifest downloads and verifies the newest manifest of an installation: from its update channel (a release of
// a repository shared by several artifacts) or, without one, from the repository's latest release.
func (u *Updater) manifest(ctx context.Context, r Receipt) (Manifest, error) {
	var m Manifest
	repo, root := r.Spec.Repository, r.Spec.RootSHA256
	base := strings.TrimRight(u.Base, "/") + "/" + repo + "/releases/latest/download/"
	if r.Spec.Channel != "" {
		base = strings.TrimRight(u.Base, "/") + "/" + repo + "/releases/download/" + r.Spec.Channel + "/"
	}
	data, err := u.get(ctx, base+ManifestName, 1<<20)
	if err != nil {
		return m, err
	}
	sig, err := u.get(ctx, base+ManifestName+".sig", 64<<10)
	if err != nil {
		return m, err
	}
	if err = Verify(data, sig, root, u.Now()); err != nil {
		return m, err
	}
	if err = json.Unmarshal(data, &m); err != nil {
		return m, err
	}
	if !strings.EqualFold(m.Repository, repo) {
		return m, errors.New("update manifest belongs to another repository")
	}
	return m, nil
}

// source identifies where an installation reads its manifest: installations sharing it share one download.
func source(r Receipt) string {
	return r.Spec.Repository + "|" + r.Spec.Channel + "|" + r.Spec.RootSHA256
}

func (u *Updater) statePath(id string) string { return filepath.Join(u.StateDir, id, "state.json") }

// LoadState returns the saved state of an installation (zero value when absent).
func (u *Updater) LoadState(id string) State {
	var s State
	if b, err := os.ReadFile(u.statePath(id)); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	return s
}

func (u *Updater) saveState(id string, s State) {
	s.Changed = u.Now()
	b, _ := json.MarshalIndent(s, "", "  ")
	_ = os.MkdirAll(filepath.Dir(u.statePath(id)), 0o755)
	_ = os.WriteFile(u.statePath(id), b, 0o644)
}

func (u *Updater) approved(id, version string) bool {
	if u.ApprovalDir == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(u.ApprovalDir, id+"."+version))
	return err == nil
}

// Approve records the user's consent (used by the session agent).
func (u *Updater) Approve(id, version string) error {
	if err := os.MkdirAll(u.ApprovalDir, 0o777); err != nil {
		return err
	}
	_ = os.Remove(filepath.Join(u.ApprovalDir, id+"."+version+".declined"))
	return os.WriteFile(filepath.Join(u.ApprovalDir, id+"."+version), []byte("yes\n"), 0o666)
}

// Check runs one update cycle and returns the shortest check interval the manifests asked for.
func (u *Updater) Check(ctx context.Context) time.Duration {
	next := 6 * time.Hour
	manifests := map[string]Manifest{}
	failed := map[string]bool{}
	u.fresh = false
	defer func() {
		if u.fresh && u.Offer != nil {
			u.Offer()
		}
	}()
	for _, r := range u.Sys.Receipts() {
		repo, root := r.Spec.Repository, r.Spec.RootSHA256
		if repo == "" || root == "" {
			continue // installed before automatic updates, or without a release repository
		}
		key := source(r)
		if failed[key] {
			continue
		}
		m, ok := manifests[key]
		if !ok {
			var err error
			if m, err = u.manifest(ctx, r); err != nil {
				u.logf("%s: %v", repo, err)
				failed[key] = true
				continue
			}
			manifests[key] = m
		}
		t, ok := m.Targets[r.Spec.Target]
		if !ok {
			continue
		}
		if d := Interval(t.Interval); d < next {
			next = d
		}
		if err := u.handle(ctx, r, m, t); err != nil {
			u.logf("%s: %v", r.ID(), err)
		}
	}
	return next
}

func (u *Updater) handle(ctx context.Context, r Receipt, m Manifest, t TargetRelease) error {
	id := r.ID()
	st := u.LoadState(id)
	stored := st.Status
	u.sessionMarks(id, &st)
	if !Newer(m.Version, r.Spec.Version) {
		// «restart» stays until the session agent restarted the application; its mark turns it
		// into «applied», which must be saved or the session agent repeats the restart forever.
		if stored != "" && stored != "applied" && st.Status != "restart" {
			u.saveState(id, State{Version: r.Spec.Version, Status: "applied", Binary: r.Binary, Title: r.title()})
		}
		return nil
	}
	if st.Version == m.Version && st.Status == "declined" && !u.approved(id, m.Version) {
		return nil
	}
	asset, ok := t.Platforms[u.Sys.Platform()]
	if !ok {
		return fmt.Errorf("release %s has no artifact for %s", m.Version, u.Sys.Platform())
	}
	policy := Effective(t)
	if st.Version != m.Version || st.Staged == "" {
		staged, err := u.download(ctx, r, m, asset)
		if err != nil {
			return err
		}
		st = State{Version: m.Version, Policy: policy, Staged: staged, Status: "staged", Binary: r.Binary, Title: r.title()}
		u.logf("%s: %s downloaded (%s)", id, m.Version, policy)
	}
	st.Policy = policy
	switch {
	case policy == "auto" || u.approved(id, m.Version) || st.Status == "approved":
		return u.apply(r, st)
	case policy == "auto-later":
		// Applied when the program is not running (next start) or when the updater starts.
		if r.Service == "" && !u.Sys.Running(r.Binary) {
			return u.apply(r, st)
		}
		st.Status = "staged"
	case policy == "user-decide":
		st.Status = "pending-approval"
		if u.Interactive && u.Offer != nil {
			u.markOffer(id, m.Version)
		} else if u.Interactive {
			yes, answered := u.Sys.Ask(r.title(), fmt.Sprintf(text("update-question"), r.title(), m.Version, r.Spec.Version))
			if answered && yes {
				st.Status = "approved"
				return u.apply(r, st)
			}
			if answered {
				st.Status = "declined"
			}
		}
	}
	u.saveState(id, st)
	return nil
}

func (u *Updater) download(ctx context.Context, r Receipt, m Manifest, a Asset) (string, error) {
	if strings.ContainsAny(a.Name, `/\`) || a.Name == "" || a.Name == "." || a.Name == ".." {
		return "", errors.New("invalid asset name")
	}
	dir := filepath.Join(u.StateDir, r.ID(), m.Version)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, a.Name)
	url := strings.TrimRight(u.Base, "/") + "/" + r.Spec.Repository + "/releases/download/" + m.Tag + "/" + a.Name
	data, err := u.get(ctx, url, 2<<30)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), a.SHA256) || (a.Size > 0 && int64(len(data)) != a.Size) {
		return "", errors.New("downloaded artifact does not match the signed manifest")
	}
	if err = os.WriteFile(path+".part", data, 0o755); err != nil {
		return "", err
	}
	return path, os.Rename(path+".part", path)
}

// apply replaces the binary (the running image keeps working until it restarts), updates the
// receipt and restarts the service and, when this process can, the running application.
func (u *Updater) apply(r Receipt, st State) error {
	id := r.ID()
	running := u.Interactive && r.Service == "" && u.Sys.Running(r.Binary)
	if r.Service != "" {
		if err := u.Sys.StopService(r.Service); err != nil {
			u.logf("%s: stop service: %v", id, err)
		}
	}
	err := replace(r.Binary, st.Staged)
	if err == nil {
		err = setVersion(r.File, st.Version)
	}
	if r.Service != "" {
		if e := u.Sys.StartService(r.Service); e != nil && err == nil {
			err = e
		}
	}
	if err != nil {
		return err
	}
	st.Status = "applied"
	if r.Spec.Mode != "service" {
		if running {
			if e := u.Sys.Restart(r.Binary); e != nil {
				u.logf("%s: restart: %v", id, e)
			}
		} else if !u.Interactive {
			st.Status = "restart" // the session agent restarts the application if it is running
		}
	}
	u.saveState(id, st)
	_ = os.RemoveAll(filepath.Join(u.StateDir, id, st.Version))
	u.logf("%s: updated to %s", id, st.Version)
	if u.Interactive {
		u.Sys.Notify(r.title(), fmt.Sprintf(text("updated"), r.title(), st.Version))
	}
	return nil
}

// replace swaps the binary. Windows can rename a running executable but not overwrite it.
func replace(binary, staged string) error {
	data, err := os.ReadFile(staged)
	if err != nil {
		return err
	}
	old := binary + ".old"
	_ = os.Remove(old)
	if err = os.Rename(binary, old); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err = os.WriteFile(binary, data, 0o755); err != nil {
		_ = os.Rename(old, binary)
		return err
	}
	_ = os.Remove(old) // fails on Windows while the old image runs; removed next time
	return nil
}

func setVersion(file, version string) error {
	if file == "" {
		return nil
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var doc map[string]any
	if err = json.Unmarshal(b, &doc); err != nil {
		return err
	}
	spec, _ := doc["Spec"].(map[string]any)
	if spec == nil {
		return errors.New("invalid installation receipt")
	}
	spec["Version"] = version
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(file, out, 0o644)
}

// markOffer asks for the «new versions» window when this version was not shown yet.
func (u *Updater) markOffer(id, version string) {
	if u.offered == nil {
		u.offered = map[string]bool{}
	}
	if !u.offered[id+"@"+version] {
		u.offered[id+"@"+version] = true
		u.fresh = true
	}
}

// Pending lists the installations with an on-demand update waiting for the user: those not
// answered yet and those the user postponed («Later»), which are offered again at every start.
func (u *Updater) Pending() []Receipt {
	var out []Receipt
	for _, r := range u.Sys.Receipts() {
		st := u.LoadState(r.ID())
		if st.Version == "" || !Newer(st.Version, r.Spec.Version) || u.approved(r.ID(), st.Version) {
			continue
		}
		if st.Status == "pending-approval" || st.Status == "declined" {
			out = append(out, r)
		}
	}
	return out
}

// Decline records «Later» for the version waiting: the window is not shown again for it until
// the KXF Updater starts again (next login or computer start).
func (u *Updater) Decline(id string) error {
	st := u.LoadState(id)
	if st.Version == "" {
		return nil
	}
	if u.ApprovalDir != "" {
		if err := os.MkdirAll(u.ApprovalDir, 0o777); err == nil {
			_ = os.WriteFile(filepath.Join(u.ApprovalDir, id+"."+st.Version+".declined"), nil, 0o666)
		}
	}
	if st.Status == "pending-approval" {
		st.Status = "declined"
		u.saveState(id, st) // ignored where the service owns the state (Windows)
	}
	return nil
}

// OfferAtStart shows the «new versions» window when the KXF Updater starts in the user's
// session and on-demand updates are waiting, postponed ones included.
func (u *Updater) OfferAtStart() {
	pending := u.Pending()
	if len(pending) == 0 || u.Offer == nil {
		return
	}
	for _, r := range pending {
		u.markOffer(r.ID(), u.LoadState(r.ID()).Version)
	}
	u.fresh = false
	u.Offer()
}

// Session runs one pass of the Windows session agent: it asks the logged-in user about
// pending updates and restarts applications that the service updated.
func (u *Updater) Session() {
	for _, r := range u.Sys.Receipts() {
		id := r.ID()
		st := u.LoadState(id)
		switch st.Status {
		case "pending-approval":
			if u.approved(id, st.Version) {
				continue
			}
			if u.Offer != nil {
				u.markOffer(id, st.Version)
				continue
			}
			yes, answered := u.Sys.Ask(r.title(), fmt.Sprintf(text("update-question"), r.title(), st.Version, r.Spec.Version))
			if !answered {
				continue
			}
			if yes {
				if err := u.Approve(id, st.Version); err != nil {
					u.logf("%s: approve: %v", id, err)
				}
				continue
			}
			_ = os.WriteFile(filepath.Join(u.ApprovalDir, id+"."+st.Version+".declined"), nil, 0o666)
		case "restart":
			// The mark says this session already restarted and announced this version: the service
			// records it as applied at its next check, so later passes must not repeat it.
			mark := filepath.Join(u.ApprovalDir, id+"."+st.Version+".restarted")
			if _, err := os.Stat(mark); err == nil || u.announced[id+"."+st.Version] {
				continue
			}
			if u.announced == nil {
				u.announced = map[string]bool{}
			}
			// Even when the mark cannot be written, this session agent announces each version once.
			u.announced[id+"."+st.Version] = true
			if u.Sys.Running(r.Binary) {
				if err := u.Sys.Restart(r.Binary); err != nil {
					u.logf("%s: restart: %v", id, err)
				}
			}
			u.Sys.Notify(r.title(), fmt.Sprintf(text("updated"), r.title(), st.Version))
			if err := os.MkdirAll(u.ApprovalDir, 0o777); err != nil {
				u.logf("%s: approvals directory: %v", id, err)
			}
			if err := os.WriteFile(mark, nil, 0o666); err != nil {
				u.logf("%s: restarted mark: %v", id, err)
			}
		}
	}
	if u.fresh && u.Offer != nil {
		u.fresh = false
		u.Offer()
	}
}

// Declined and restarted marks written by the session agent are read back by the service.
func (u *Updater) sessionMarks(id string, st *State) {
	if u.ApprovalDir == "" || u.Interactive {
		return
	}
	if _, err := os.Stat(filepath.Join(u.ApprovalDir, id+"."+st.Version+".declined")); err == nil && st.Status == "pending-approval" {
		st.Status = "declined"
	}
	if _, err := os.Stat(filepath.Join(u.ApprovalDir, id+"."+st.Version+".restarted")); err == nil && st.Status == "restart" {
		st.Status = "applied"
	}
}

func text(key string) string {
	pt := os.Getenv("KXF_LANG")
	if pt == "" {
		pt = os.Getenv("LANG")
	}
	en := map[string]string{
		"update-question":        "A new version of %s is available (%s; installed: %s).\nInstall it now? The program restarts.",
		"updated":                "%s was updated to %s.",
		"service-timeout":        "the update service did not apply the update; check that the KXF Updater service is running",
		"no-uninstaller":         "no uninstaller recorded; remove it from its installer",
		"removing":               "Removing",
		"removed-all":            "KXF Updater and the KXF applications were removed.",
		"removed-updater":        "KXF Updater was removed. The applications stay installed, without automatic updates.",
		"remove-failed":          "The removal did not finish:",
		"remove-title":           "Uninstall KXF Updater",
		"remove-question":        "What do you want to remove?",
		"remove-updater":         "KXF Updater only (the applications stay, without automatic updates)",
		"remove-apps":            "KXF Updater and every KXF application",
		"remove-none":            "No KXF application is installed.",
		"remove-installed":       "Installed applications:",
		"remove-confirm-all":     "Uninstall every KXF application and the KXF Updater?",
		"remove-confirm-updater": "Remove the KXF Updater? The applications stay installed, without automatic updates.",
	}
	ptm := map[string]string{
		"update-question":        "Está disponível uma nova versão de %s (%s; instalada: %s).\nInstalar agora? O programa é reiniciado.",
		"updated":                "%s foi atualizado para %s.",
		"service-timeout":        "o serviço de atualizações não aplicou a atualização; confirme que o serviço KXF Updater está em execução",
		"no-uninstaller":         "sem desinstalador registado; remova-a pelo respetivo instalador",
		"removing":               "A remover",
		"removed-all":            "O KXF Updater e as aplicações KXF foram removidos.",
		"removed-updater":        "O KXF Updater foi removido. As aplicações continuam instaladas, sem atualizações automáticas.",
		"remove-failed":          "A remoção não terminou:",
		"remove-title":           "Desinstalar KXF Updater",
		"remove-question":        "O que pretende remover?",
		"remove-updater":         "Apenas o KXF Updater (as aplicações ficam, sem atualizações automáticas)",
		"remove-apps":            "O KXF Updater e todas as aplicações KXF",
		"remove-none":            "Nenhuma aplicação KXF instalada.",
		"remove-installed":       "Aplicações instaladas:",
		"remove-confirm-all":     "Desinstalar todas as aplicações KXF e o KXF Updater?",
		"remove-confirm-updater": "Remover o KXF Updater? As aplicações continuam instaladas, sem atualizações automáticas.",
	}
	if strings.HasPrefix(pt, "en") {
		return en[key]
	}
	return ptm[key]
}

// Startup applies the auto-later updates downloaded before: it runs when the updater service
// starts (computer start or login), before the user works with the programs.
func (u *Updater) Startup() {
	for _, r := range u.Sys.Receipts() {
		st := u.LoadState(r.ID())
		if st.Status == "staged" && st.Policy == "auto-later" && st.Staged != "" && Newer(st.Version, r.Spec.Version) {
			if err := u.apply(r, st); err != nil {
				u.logf("%s: %v", r.ID(), err)
			}
		}
	}
}

// Loop checks for updates until ctx ends.
func (u *Updater) Loop(ctx context.Context, first time.Duration) {
	u.Startup()
	wait := first
	for {
		// Wait for the interval, or for a check asked by the KXF Updater window.
		deadline := u.Now().Add(wait)
		for u.Now().Before(deadline) && !u.takeTrigger() {
			select {
			case <-ctx.Done():
				return
			case <-time.After(10 * time.Second):
			}
		}
		wait = u.Check(ctx)
	}
}

func readReceipts(pattern string) []Receipt {
	files, _ := filepath.Glob(pattern)
	var out []Receipt
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var r Receipt
		if json.Unmarshal(b, &r) == nil && r.Binary != "" {
			r.File = f
			out = append(out, r)
		}
	}
	return out
}
