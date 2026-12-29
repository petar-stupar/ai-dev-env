package namespace

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/petar-stupar/ai-dev-env/internal/config"
	"github.com/petar-stupar/ai-dev-env/internal/stacks"
)

func TestHostSecretsOrder(t *testing.T) {
	sec := stacks.BuildSecret{ID: "github_token", Env: []string{"GITHUB_TOKEN", "GH_TOKEN"}, GH: true}
	ghCalls := 0
	gh := func(token string, err error) func(context.Context) (string, error) {
		return func(context.Context) (string, error) { ghCalls++; return token, err }
	}
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	tests := []struct {
		name      string
		env       map[string]string
		gh        func(context.Context) (string, error)
		val, from string
		ghCalled  bool
	}{
		{"first env wins", map[string]string{"GITHUB_TOKEN": "a", "GH_TOKEN": "b"}, gh("c", nil), "a", "GITHUB_TOKEN", false},
		{"blank env skipped", map[string]string{"GITHUB_TOKEN": "  ", "GH_TOKEN": "b"}, gh("c", nil), "b", "GH_TOKEN", false},
		{"gh last", nil, gh("c\n", nil), "c", "gh auth token", true},
		{"gh fails", nil, gh("", errors.New("not signed in")), "", "", true},
		{"no gh", nil, nil, "", "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ghCalls = 0
			v, from := HostSecrets(env(tc.env), tc.gh)(context.Background(), sec)
			if v != tc.val || from != tc.from {
				t.Errorf("got %q from %q, want %q from %q", v, from, tc.val, tc.from)
			}
			if (ghCalls > 0) != tc.ghCalled {
				t.Errorf("gh called %d times", ghCalls)
			}
		})
	}
	// gh is not consulted for a secret that does not ask for it.
	ghCalls = 0
	if v, _ := HostSecrets(env(nil), gh("c", nil))(context.Background(), stacks.BuildSecret{ID: "x", Env: []string{"X"}}); v != "" || ghCalls != 0 {
		t.Errorf("got %q, gh calls %d", v, ghCalls)
	}
}

func secretCatalog() map[string]*stacks.Stack {
	cat := testCatalog()
	cat["priv"] = &stacks.Stack{Name: "priv", Order: 65, Requires: []string{"base"}, Fragment: "RUN echo priv\n",
		BuildSecrets: []stacks.BuildSecret{{ID: "github_token", Env: []string{"GITHUB_TOKEN"}, GH: true}},
		Hooks:        map[string]stacks.File{}, Files: map[string]stacks.File{}, Contrib: map[string][]byte{}}
	return cat
}

func TestBuildPassesSecrets(t *testing.T) {
	for _, tc := range []struct {
		name, value, msg string
		secret           bool
	}{
		{"found", "tok123", "build secret github_token: from GITHUB_TOKEN", true},
		{"missing", "", "build secret github_token: not found (looked in GITHUB_TOKEN, gh auth token); building without it", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			h.m.Catalog = func() (map[string]*stacks.Stack, error) { return secretCatalog(), nil }
			h.m.Secrets = HostSecrets(func(k string) string {
				if k == "GITHUB_TOKEN" {
					return tc.value
				}
				return ""
			}, nil)
			h.save("web", &config.State{Stacks: []string{"priv"}})
			h.phase("web", NoImage, "")
			h.ok("build")
			h.imageID(ImageBase("web"), "sha256:base2")
			if err := h.m.Build(ctx, "web", false); err != nil {
				t.Fatal(err)
			}
			var build []string
			var env []string
			for _, c := range h.rec.Calls() {
				if len(c.Args) > 0 && c.Args[0] == "build" {
					build, env = c.Args, c.Env
				}
			}
			argv := strings.Join(build, " ")
			if got := strings.Contains(argv, "--secret id=github_token,env=AIDE_SECRET_GITHUB_TOKEN"); got != tc.secret {
				t.Errorf("--secret in argv = %v: %s", got, argv)
			}
			if tc.value != "" && (strings.Contains(argv, tc.value) || strings.Contains(h.out.String(), tc.value)) {
				t.Errorf("the token leaked into argv or output")
			}
			wantEnv := ""
			if tc.secret {
				wantEnv = "AIDE_SECRET_GITHUB_TOKEN=" + tc.value
			}
			if strings.Join(env, ",") != wantEnv {
				t.Errorf("env = %q, want %q", env, wantEnv)
			}
			if !strings.Contains(h.out.String(), tc.msg) {
				t.Errorf("output lacks %q:\n%s", tc.msg, h.out.String())
			}
		})
	}
}
