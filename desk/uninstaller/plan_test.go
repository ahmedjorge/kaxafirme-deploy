package main

import (
	"os"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T) Env {
	home := t.TempDir()
	root := filepath.Join(home, ".local", "opt", appName)
	state := filepath.Join(home, ".local", "share", appName)
	os.MkdirAll(root, 0o755)
	os.MkdirAll(filepath.Join(state, "data"), 0o755)
	os.WriteFile(filepath.Join(root, appName), []byte("x"), 0o755)
	return Env{Home: home, Root: root, Exe: filepath.Join(root, "kaxafirme-uninstall")}
}

func TestAppModeKeepsState(t *testing.T) {
	e := fixture(t)
	p, err := buildPlan(e, ModeApp)
	if err != nil || len(p.RemoveFS) != 1 || p.RemoveFS[0] != e.Root {
		t.Fatalf("plano --app inesperado: %+v %v", p, err)
	}
}

func TestAllModeIncludesState(t *testing.T) {
	e := fixture(t)
	p, err := buildPlan(e, ModeAll)
	if err != nil || len(p.RemoveFS) != 2 || p.RemoveFS[1] != p.State {
		t.Fatalf("plano --all inesperado: %+v %v", p, err)
	}
}

func TestRefusals(t *testing.T) {
	e := fixture(t)
	os.MkdirAll(filepath.Join(e.Home, ".local", "opt", ".git"), 0o755)
	if _, err := buildPlan(e, ModeApp); err == nil {
		t.Fatal("devia recusar árvore dentro de repositório git")
	}
	e = fixture(t)
	os.Remove(filepath.Join(e.Root, appName))
	if _, err := buildPlan(e, ModeApp); err == nil {
		t.Fatal("devia recusar pasta sem launcher")
	}
	e = fixture(t)
	e.State = e.Home
	if _, err := buildPlan(e, ModeAll); err == nil {
		t.Fatal("devia recusar a home como estado")
	}
	e.State = filepath.Join(e.Home, "Documentos")
	os.MkdirAll(e.State, 0o755)
	if _, err := buildPlan(e, ModeAll); err == nil {
		t.Fatal("devia recusar pasta de estado desconhecida")
	}
}
