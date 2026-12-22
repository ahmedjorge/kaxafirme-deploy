package promote

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublishNextUsesCopiedAuthWithoutDockerInfoUsername(t *testing.T) {
	dir, logFile := fakeDockerEnv(t)
	if err := os.Remove(filepath.Join(dir, "config.json")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PROMOTE_DOCKER_CONFIG", "")
	t.Setenv("HOME", t.TempDir())
	dockerPath := filepath.Join(filepath.SplitList(os.Getenv("PATH"))[0], "docker")
	docker, err := os.ReadFile(dockerPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dockerPath, bytes.ReplaceAll(docker, []byte("echo \"Username: tester\""), []byte("echo 'Server: Docker Engine'")), 0755); err != nil {
		t.Fatal(err)
	}
	stored := filepath.Join(os.Getenv("HOME"), ".promote", "brainsoftstp")
	if err := os.MkdirAll(stored, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stored, "config.json"), []byte(`{"auths":{"https://index.docker.io/v1/":{"auth":"dGVzdDp0ZXN0"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	c := NewCtx(dir, "", os.Getenv, nil, &out, &out)
	if code := Guard(func() int { return c.CmdAuth([]string{"copy", "brainsoftstp"}) }); code != 0 {
		t.Fatalf("auth copy: %d: %s", code, &out)
	}
	if code, output := runPublishNext(t, dir, "prod"); code != 0 {
		t.Fatalf("publish next: %d: %s", code, output)
	}
	calls, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatal(err)
	}
	profile := filepath.Join(dir, ".promote", "brainsoftstp")
	if !strings.Contains(string(calls), "--config "+profile+" push --quiet ") {
		t.Fatalf("push did not use copied profile: %s", calls)
	}
}

func TestCheckDockerAuthCredentialHelper(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	helper := "#!/bin/sh\nread registry\n[ \"$1\" = get ] && [ \"$registry\" = https://index.docker.io/v1/ ] || exit 1\nprintf '%s' '{\"Username\":\"tester\",\"Secret\":\"test-secret\"}'\n"
	if err := os.WriteFile(filepath.Join(bin, "docker-credential-kxf-test"), []byte(helper), 0755); err != nil {
		t.Fatal(err)
	}
	for _, config := range []string{`{"credsStore":"kxf-test"}`, `{"credHelpers":{"https://index.docker.io/v1/":"kxf-test"}}`} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(config), 0600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		c := NewCtx(dir, "", func(string) string { return "" }, nil, &out, &out)
		if got := c.CheckDockerAuth(); got != "authenticated" {
			t.Fatalf("helper credentials were not recognised: %s", got)
		}
		if out.Len() != 0 {
			t.Fatal("credential helper output must remain private")
		}
	}
}

func TestDefaultDockerAuthProfile(t *testing.T) {
	for _, tc := range []struct {
		name     string
		profiles []string
		legacy   bool
		explicit string
		want     string
	}{
		{name: "no profiles"},
		{name: "single profile", profiles: []string{"first"}, want: ".promote/first"},
		{name: "multiple profiles", profiles: []string{"first", "second"}},
		{name: "legacy config", profiles: []string{"first"}, legacy: true},
		{name: "explicit config", profiles: []string{"first"}, explicit: "selected", want: "selected"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, profile := range tc.profiles {
				p := filepath.Join(dir, ".promote", profile)
				if err := os.MkdirAll(p, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(p, "config.json"), []byte(`{}`), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.legacy {
				if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{}`), 0600); err != nil {
					t.Fatal(err)
				}
			}
			c := NewCtx(dir, "", func(key string) string {
				if key == "PROMOTE_DOCKER_CONFIG" && tc.explicit != "" {
					return filepath.Join(dir, tc.explicit)
				}
				return ""
			}, nil, &bytes.Buffer{}, &bytes.Buffer{})
			want := filepath.Join(dir, tc.want)
			if c.DockerConfig != want || c.lookup("PROMOTE_DOCKER_CONFIG") != want {
				t.Fatalf("got %q, want %q", c.DockerConfig, want)
			}
		})
	}
}

func TestCheckDockerAuthUsesSelectedRegistryCredentials(t *testing.T) {
	for _, tc := range []struct {
		name, config, want string
	}{
		{"hub", `{"auths":{"https://index.docker.io/v1/":{"auth":"dGVzdDp0ZXN0"}}}`, "authenticated"},
		{"token", `{"auths":{"docker.io":{"identitytoken":"test-token"}}}`, "authenticated"},
		{"other registry", `{"auths":{"ghcr.io":{"auth":"dGVzdDp0ZXN0"}}}`, "unauthenticated"},
		{"empty entry", `{"auths":{"https://index.docker.io/v1/":{}}}`, "unauthenticated"},
		{"empty config", `{}`, "unauthenticated"},
		{"invalid config", `{`, "unauthenticated"},
		{"missing helper", `{"credsStore":"kxf-test-missing"}`, "unauthenticated"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(tc.config), 0600); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			c := NewCtx(dir, "", func(string) string { return "" }, nil, &out, &out)
			if got := c.CheckDockerAuth(); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
			if out.Len() != 0 {
				t.Fatal("credential check must not emit config or helper output")
			}
		})
	}
}
