package namespace

import (
	"context"
	"os/exec"
	"strings"

	"github.com/petar-stupar/ai-dev-env/internal/stacks"
)

// SecretSource finds the host value of a build secret. It returns the value
// and a description of where it came from (an environment variable's name,
// or "gh auth token"), or two empty strings when there is none. It must never
// log or print the value.
type SecretSource func(ctx context.Context, s stacks.BuildSecret) (value, from string)

// HostSecrets looks a build secret up on the host: the first non-empty
// variable of s.Env, then, when s.GH is set, the output of `gh auth token`.
// env looks up environment variables; ghToken runs `gh auth token` and may
// be nil (no gh).
func HostSecrets(env func(string) string, ghToken func(ctx context.Context) (string, error)) SecretSource {
	return func(ctx context.Context, s stacks.BuildSecret) (string, string) {
		for _, name := range s.Env {
			if v := strings.TrimSpace(env(name)); v != "" {
				return v, name
			}
		}
		if s.GH && ghToken != nil {
			if v, err := ghToken(ctx); err == nil {
				if v = strings.TrimSpace(v); v != "" {
					return v, "gh auth token"
				}
			}
		}
		return "", ""
	}
}

// GHAuthToken runs `gh auth token` on the host, when gh is installed. Its
// stderr is discarded: a gh that is not signed in only means "no token".
func GHAuthToken(ctx context.Context) (string, error) {
	bin, err := exec.LookPath("gh")
	if err != nil {
		return "", err
	}
	out, err := exec.CommandContext(ctx, bin, "auth", "token").Output()
	return string(out), err
}

// buildSecrets resolves every secret the stacks ask for. Each is reported by
// id and source, never by value; one without a value is left out and the
// build goes on, since the fragment mounts it with required=false.
func (m *Manager) buildSecrets(ctx context.Context, res *stacks.Resolution) map[string]string {
	want := res.BuildSecrets()
	if len(want) == 0 {
		return nil
	}
	out := map[string]string{}
	for _, s := range want {
		var v, from string
		if m.Secrets != nil {
			v, from = m.Secrets(ctx, s)
		}
		if v == "" {
			m.printf("build secret %s: not found (%s); building without it", s.ID, secretHint(s))
			continue
		}
		m.printf("build secret %s: from %s", s.ID, from)
		out[s.ID] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// secretHint names where a secret is looked for.
func secretHint(s stacks.BuildSecret) string {
	where := append([]string(nil), s.Env...)
	if s.GH {
		where = append(where, "gh auth token")
	}
	return "looked in " + strings.Join(where, ", ")
}
