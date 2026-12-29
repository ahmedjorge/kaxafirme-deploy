package native

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// A program that installs its own system service needs no entry in kaxf.yml: it carries the
// self-service marker (selfServiceMarker) and answers two commands, run by the installer as the user.
// The program asks for administrator rights itself and returns only when it has finished:
//
//	<program> kxf-setup   after the files are installed
//	<program> kxf-remove  before they are removed
const (
	setupCommand  = "kxf-setup"
	removeCommand = "kxf-remove"
)

// selfServiceMarker is assembled while running, so that the KXF programs themselves, which
// carry this code, are not taken for one that declares it.
func selfServiceMarker() []byte {
	return []byte(strings.Join([]string{"kxf", "self", "service/v1"}, "-"))
}

// RunSetup lets the program just installed (payload) finish its own installation.
func RunSetup(s Spec, payload []byte) error {
	if s.Mode != "application" || !bytes.Contains(payload, selfServiceMarker()) {
		return nil
	}
	program, e := programPath(s)
	if e != nil {
		return e
	}
	return runStep(program, setupCommand, "the program could not finish its installation")
}

// RunRemove undoes it, before the uninstall. When it fails nothing is removed, so the
// uninstall can be tried again. What is asked is the installed program itself, at a computed
// path: the receipt, which the user can edit, names nothing that is run.
func RunRemove(s Spec) error {
	program, e := programPath(s)
	if e != nil {
		return e
	}
	payload, e := os.ReadFile(program)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	if !bytes.Contains(payload, selfServiceMarker()) {
		return nil
	}
	return runStep(program, removeCommand, "the program could not be removed from the system")
}

// programPath is where an application installation keeps its program.
func programPath(s Spec) (string, error) {
	dir, e := root(s)
	if e != nil {
		return "", e
	}
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(dir, id(s)+".exe"), nil
	case "darwin":
		return filepath.Join(dir, "Contents", "MacOS", id(s)), nil
	}
	return filepath.Join(dir, id(s)), nil
}

func runStep(program, command, failure string) error {
	var output strings.Builder
	cmd := exec.Command(program, command)
	cmd.Dir = filepath.Dir(program)
	cmd.Stdout, cmd.Stderr = &output, &output
	if e := cmd.Run(); e != nil {
		text := strings.TrimSpace(output.String())
		if len(text) > 500 {
			text = text[len(text)-500:]
		}
		return fmt.Errorf("%s: %w %s", Text(failure), e, text)
	}
	return nil
}
