package docker_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/petar-stupar/ai-dev-env/internal/docker"
	"github.com/petar-stupar/ai-dev-env/internal/docker/fake"
)

func TestBuildSecretsTravelInEnvNotArgv(t *testing.T) {
	rec := &fake.Recorder{}
	c := &docker.Client{R: rec}
	_, err := c.Build(context.Background(), docker.BuildSpec{Tag: "aide-x:base", Dir: "/tmp/ctx",
		Secrets: map[string]string{"github_token": "s3cret", "a_b": "v2"}})
	if err != nil {
		t.Fatal(err)
	}
	call := rec.Calls()[0]
	want := "build -t aide-x:base --secret id=a_b,env=AIDE_SECRET_A_B --secret id=github_token,env=AIDE_SECRET_GITHUB_TOKEN /tmp/ctx"
	if got := strings.Join(call.Args, " "); got != want {
		t.Errorf("argv\n got %s\nwant %s", got, want)
	}
	for _, a := range call.Args {
		if strings.Contains(a, "s3cret") || strings.Contains(a, "v2") {
			t.Errorf("a secret value is in argv: %q", a)
		}
	}
	if !slices.Equal(call.Env, []string{"AIDE_SECRET_A_B=v2", "AIDE_SECRET_GITHUB_TOKEN=s3cret"}) {
		t.Errorf("env = %q", call.Env)
	}
}
