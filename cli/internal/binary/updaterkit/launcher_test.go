//go:build !windows

package updaterkit

import (
	"bufio"
	"encoding/json"
	"net"
	"path/filepath"
	"testing"
)

// The launcher brings a running instance to the front through kxf-control/1.
func TestFocusRunning(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "app.ctl")
	if focusRunning(sock) {
		t.Fatal("focus without an instance")
	}
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	got := make(chan string, 4)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			var req struct{ Cmd string }
			line, _ := bufio.NewReader(c).ReadBytes('\n')
			_ = json.Unmarshal(line, &req)
			got <- req.Cmd
			_ = json.NewEncoder(c).Encode(map[string]any{"ok": true})
			c.Close()
		}
	}()
	if !focusRunning(sock) {
		t.Fatal("running instance not focused")
	}
	if a, b := <-got, <-got; a != "hello" || b != "focus" {
		t.Fatal(a, b)
	}
}
