package promote

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRootHelpDoesNotRequireProject(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, command := range RootCommands {
		for _, language := range []string{"pt-PT", "en-US"} {
			var out bytes.Buffer
			code := RunRoot(command, []string{"--help"}, func(key string) string {
				if key == "KXF_LANG" {
					return language
				}
				if key == "KXF_HOME" {
					return "/missing-project"
				}
				return ""
			}, nil, &out, &out)
			label := "Usage:"
			if language == "pt-PT" {
				label = "Uso:"
			}
			if code != 0 || !strings.Contains(out.String(), label) || !strings.Contains(out.String(), "kxf "+command) || strings.Contains(out.String(), "bin/promote") {
				t.Fatalf("%s/%s: %d: %s", command, language, code, &out)
			}
		}
	}
}

func TestRootAuthListAndCreateDoNotLoadProject(t *testing.T) {
	_, logFile := fakeDockerEnv(t)
	t.Chdir(t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("KXF_HOME", filepath.Join(t.TempDir(), "missing"))
	var out bytes.Buffer
	if code := RunRoot("auth", []string{"create", "kxf-test-user"}, os.Getenv, strings.NewReader(""), &out, &out); code != 0 {
		t.Fatalf("create: %d: %s", code, &out)
	}
	calls, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(calls), "login -u kxf-test-user") || strings.Contains(out.String(), "STAGE:") {
		t.Fatalf("auth create did not run independently: %s\n%s", calls, &out)
	}
	profile := filepath.Join(os.Getenv("HOME"), ".promote", "kxf-test-user")
	if err := os.WriteFile(filepath.Join(profile, "config.json"), []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := RunRoot("auth", []string{"list"}, os.Getenv, nil, &out, &out); code != 0 || !strings.Contains(out.String(), "kxf-test-user") {
		t.Fatalf("list: %d: %s", code, &out)
	}
}

func TestRootAuthCopyUsesSelectedProject(t *testing.T) {
	project, home := t.TempDir(), t.TempDir()
	t.Chdir(t.TempDir())
	t.Setenv("KXF_HOME", project)
	t.Setenv("HOME", home)
	if err := os.WriteFile(filepath.Join(project, "promote.yml"), []byte("stages: [main, prod]\n"), 0600); err != nil {
		t.Fatal(err)
	}
	stored := filepath.Join(home, ".promote", "kxf-test-user")
	if err := os.MkdirAll(stored, 0700); err != nil {
		t.Fatal(err)
	}
	config := []byte(`{"auths":{"docker.io":{"auth":"test-only"}}}`)
	if err := os.WriteFile(filepath.Join(stored, "config.json"), config, 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if code := RunRoot("auth", []string{"copy", "kxf-test-user"}, os.Getenv, nil, &out, &out); code != 0 {
		t.Fatalf("copy: %d: %s", code, &out)
	}
	copied, err := os.ReadFile(filepath.Join(project, ".promote", "kxf-test-user", "config.json"))
	if err != nil || !bytes.Equal(config, copied) {
		t.Fatal("profile was not copied to the selected project")
	}
	if strings.Contains(out.String(), "test-only") || strings.Contains(out.String(), "STAGE:") {
		t.Fatal("auth copy must not print credentials or load the stack")
	}
}

func TestRootInitCreatesNewProjectInCurrentDirectory(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("KXF_HOME", filepath.Join(t.TempDir(), "missing"))
	var out bytes.Buffer
	if code := RunRoot("init", []string{"--config-only"}, os.Getenv, strings.NewReader("\n\n\n\n\n"), &out, &out); code != 0 {
		t.Fatalf("init: %d: %s", code, &out)
	}
	if !fileExists(filepath.Join(dir, "kaxf.yml")) {
		t.Fatal("init did not create the project in the current directory")
	}
}
