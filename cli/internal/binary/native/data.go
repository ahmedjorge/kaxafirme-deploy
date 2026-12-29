package native

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Binaries and data never share a folder. The program lives in the installation folder, which
// is deleted by every uninstall and reinstall; its data and configuration live in the data
// root, which is only deleted when the user asks for it. The KXF Launcher gives the program
// both folders (KXF_DATA_DIR, KXF_CONFIG_DIR) and starts it in the data folder.
//
// A program that also keeps data elsewhere carries the data marker (dataMarker) and answers
// `<program> kxf-purge`, run after the uninstall when the user chose to remove the data.
const purgeCommand = "kxf-purge"

// dataMarker is assembled while running, for the same reason as selfServiceMarker.
func dataMarker() []byte { return []byte(strings.Join([]string{"kxf", "data/v1"}, "-")) }

// DataRoots are the folders that may hold the data of an installation: the user's and, on
// Windows, the one of the service under ProgramData. Each has data\ and config\ inside.
func DataRoots(s Spec) []string {
	if !valid.MatchString(s.Project) || !valid.MatchString(s.Target) {
		return nil
	}
	h, e := os.UserHomeDir()
	if e != nil {
		return nil
	}
	switch runtime.GOOS {
	case "windows":
		var out []string
		if b := os.Getenv("LOCALAPPDATA"); b != "" {
			out = append(out, filepath.Join(b, "KXF", "data", id(s)))
		}
		if b := os.Getenv("ProgramData"); b != "" {
			out = append(out, filepath.Join(b, "KXF", id(s)))
		}
		return out
	case "darwin":
		return []string{filepath.Join(h, "Library", "Application Support", "KXF", id(s))}
	}
	return []string{filepath.Join(h, ".local", "share", "kxf-data", id(s))}
}

// Remove uninstalls and, with purge, also deletes the data and configuration.
func Remove(s Spec, purge bool) error {
	if e := RunRemove(s); e != nil {
		return e
	}
	if !purge {
		return Uninstall(s)
	}
	// The program's own purge runs from a copy, once nothing of the installation is running.
	copyOf, cleanup, e := purgeProgram(s)
	if e != nil {
		return e
	}
	defer cleanup()
	if e = Uninstall(s); e != nil {
		return e
	}
	if copyOf != "" {
		if e = runStep(copyOf, purgeCommand, "the program data could not be removed"); e != nil {
			return e
		}
	}
	for _, dir := range DataRoots(s) {
		if e = removeAll(dir); e != nil {
			return e
		}
	}
	return nil
}

// purgeProgram copies the installed program to a temporary folder when it declares its own
// data. The paths are computed: the receipt, which the user can edit, names nothing run.
func purgeProgram(s Spec) (string, func(), error) {
	none := func() {}
	program, e := programPath(s)
	if e != nil {
		return "", none, e
	}
	candidates := []string{program}
	if dir := systemDirOf(s); dir != "" {
		candidates = append(candidates, filepath.Join(dir, id(s)+".exe"))
	}
	for _, p := range candidates {
		payload, e := os.ReadFile(p)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return "", none, e
		}
		if !bytes.Contains(payload, dataMarker()) {
			continue
		}
		tmp, e := os.MkdirTemp("", "kxf-purge-")
		if e != nil {
			return "", none, e
		}
		cleanup := func() { _ = os.RemoveAll(tmp) }
		out := filepath.Join(tmp, filepath.Base(p))
		if e = copyFile(p, out); e != nil {
			cleanup()
			return "", none, e
		}
		return out, cleanup, nil
	}
	return "", none, nil
}

// rescue keeps what the program wrote next to its binary (older installations started it
// there): anything KXF did not put in the installation folder moves to the data folder.
func rescue(s Spec, dir string) error {
	if runtime.GOOS == "darwin" { // an application bundle
		return nil
	}
	roots := DataRoots(s)
	if len(roots) == 0 {
		return nil
	}
	entries, e := os.ReadDir(dir)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	own := map[string]bool{"kxf-install.json": true, "kxf-service.exe": true, "kxf-launcher.exe": true, uninstallerName(): true, id(s): true, id(s) + ".exe": true}
	for _, entry := range entries {
		name := entry.Name()
		if own[strings.TrimSuffix(name, ".old")] || strings.HasPrefix(name, "~removed-") {
			continue
		}
		target := filepath.Join(roots[0], "data", "recovered")
		if e = os.MkdirAll(target, 0700); e != nil {
			return e
		}
		to := filepath.Join(target, name)
		_ = os.RemoveAll(to)
		if e = os.Rename(filepath.Join(dir, name), to); e != nil {
			return e
		}
	}
	return nil
}
