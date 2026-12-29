package stacks

import (
	"testing"
	"testing/fstest"
)

func TestBuildSecretsValidation(t *testing.T) {
	tests := []struct {
		name    string
		secrets []BuildSecret
		err     string
	}{
		{"ok env", []BuildSecret{{ID: "github_token", Env: []string{"GITHUB_TOKEN"}}}, ""},
		{"ok gh", []BuildSecret{{ID: "github_token", GH: true}}, ""},
		{"bad id", []BuildSecret{{ID: "Git-Hub", GH: true}}, `invalid id "Git-Hub"`},
		{"twice", []BuildSecret{{ID: "a", GH: true}, {ID: "a", GH: true}}, "id a given twice"},
		{"no source", []BuildSecret{{ID: "a"}}, "a has no source"},
		{"bad env", []BuildSecret{{ID: "a", Env: []string{"lower"}}}, `invalid environment variable "lower"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := mk("x", 1)
			s.BuildSecrets = tc.secrets
			err := ValidateStack(s)
			if tc.err == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			errContains(t, err, tc.err)
		})
	}
}

func TestBuildSecretsFromStackJSON(t *testing.T) {
	fsys := fstest.MapFS{
		"base/stack.json": {Data: []byte(`{"order":0}`)},
		"p/stack.json":    {Data: []byte(`{"order":1,"requires":"base","buildSecrets":[{"id":"github_token","env":["GITHUB_TOKEN","GH_TOKEN"],"gh":true}]}`)},
		"q/stack.json":    {Data: []byte(`{"order":2,"requires":"base","buildSecrets":[{"id":"github_token","envs":["X"]}]}`)},
	}
	if _, err := loadCatalog(fsys); err == nil {
		t.Fatal("a misspelt buildSecrets field was accepted")
	}
	delete(fsys, "q/stack.json")
	cat, err := loadCatalog(fsys)
	if err != nil {
		t.Fatal(err)
	}
	eq(t, cat["p"].BuildSecrets, []BuildSecret{{ID: "github_token", Env: []string{"GITHUB_TOKEN", "GH_TOKEN"}, GH: true}})
}

func TestResolutionBuildSecretsMerge(t *testing.T) {
	a := mk("a", 1, requires("base"))
	a.BuildSecrets = []BuildSecret{{ID: "tok", Env: []string{"A", "B"}}}
	b := mk("b", 2, requires("base"))
	b.BuildSecrets = []BuildSecret{{ID: "tok", Env: []string{"B", "C"}, GH: true}, {ID: "other", GH: true}}
	r := mustResolve(t, catalogOf(mk("base", 0), a, b), "a", "b")
	eq(t, r.BuildSecrets(), []BuildSecret{
		{ID: "tok", Env: []string{"A", "B", "C"}, GH: true},
		{ID: "other", GH: true},
	})
	if got := mustResolve(t, catalogOf(mk("base", 0)), "base").BuildSecrets(); got != nil {
		t.Errorf("no stack asks for a secret, got %v", got)
	}
}

func TestResolveRemovedStack(t *testing.T) {
	_, err := Resolve(catalogOf(mk("base", 0)), []string{"dotnet8"})
	errContains(t, err, "stack dotnet8 was removed from aide; use dotnet10 or dotnet11")
}

// The embedded plumber stack asks for the GitHub token the README documents.
func TestPlumberAsksForGitHubToken(t *testing.T) {
	cat, err := Catalog()
	if err != nil {
		t.Fatal(err)
	}
	eq(t, cat["plumber"].BuildSecrets, []BuildSecret{{ID: "github_token", Env: []string{"GITHUB_TOKEN", "GH_TOKEN"}, GH: true}})
	if _, ok := cat["dotnet8"]; ok {
		t.Error("dotnet8 is still in the catalog")
	}
}
