package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"hop.top/rsx/internal/model"
)

func isolatedApp(t *testing.T) *App {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	t.Setenv("RSX_CACHE_PATH", filepath.Join(home, "cache", "rsx.db"))
	t.Setenv("NO_COLOR", "1")
	unsetEnv(t, "GITHUB_TOKEN")
	unsetEnv(t, "GH_TOKEN")
	unsetEnv(t, "OPENAI_API_KEY")
	app, err := NewApp(nil)
	if err != nil {
		t.Fatal(err)
	}
	return app
}

func runRoot(t *testing.T, app *App, args ...string) string {
	t.Helper()
	root := newTestRoot(app)
	out := new(bytes.Buffer)
	root.Cmd.SetOut(out)
	root.Cmd.SetErr(new(bytes.Buffer))
	root.Cmd.SetArgs(args)
	if err := root.Cmd.Execute(); err != nil {
		t.Fatalf("rsx %v: %v", args, err)
	}
	return out.String()
}

func TestFormatJSONAndYAMLSingleDocument(t *testing.T) {
	cases := [][]string{
		{"version"},
		{"config", "show"},
		{"config", "set", "default_mode", "quick"},
		{"config", "set", "github_token", "abcdefghijkl"},
		{"licensed", "cache", "@empty"},
		{"licensed", "status", "@empty"},
		{"audit", "@empty"},
		{"policy", "test", "@empty"},
	}
	for _, args := range cases {
		for _, format := range []string{"json", "yaml"} {
			t.Run(strings.Join(args, "_")+"/"+format, func(t *testing.T) {
				app := isolatedApp(t)
				empty := t.TempDir()
				full := make([]string, 0, len(args)+2)
				for _, a := range args {
					if a == "@empty" {
						a = empty
					}
					full = append(full, a)
				}
				full = append(full, "--format", format)
				out := runRoot(t, app, full...)

				var doc map[string]any
				var err error
				if format == "json" {
					dec := json.NewDecoder(strings.NewReader(out))
					err = dec.Decode(&doc)
					if err == nil && dec.More() {
						t.Fatalf("more than one document: %q", out)
					}
				} else {
					err = yaml.Unmarshal([]byte(out), &doc)
				}
				if err != nil || len(doc) == 0 {
					t.Fatalf("stdout is not one %s document: %v\n%q", format, err, out)
				}
				if strings.Contains(out, "\x1b") {
					t.Fatalf("ANSI in structured output: %q", out)
				}
			})
		}
	}
}

func TestConfigSetMasksSecretsInOutput(t *testing.T) {
	app := isolatedApp(t)
	out := runRoot(t, app, "config", "set", "github_token", "abcdefghijkl", "--format", "json")
	if strings.Contains(out, "abcdefghijkl") {
		t.Fatalf("secret echoed: %q", out)
	}
}

func TestLegacyJSONFlagStillWorks(t *testing.T) {
	app := isolatedApp(t)
	out := runRoot(t, app, "audit", t.TempDir(), "--json")
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("--json not a document: %v\n%q", err, out)
	}
}

func TestHumanOutputHasNoANSIUnderNoColor(t *testing.T) {
	app := isolatedApp(t)
	for _, args := range [][]string{
		{"audit", t.TempDir()},
		{"policy", "test", t.TempDir()},
	} {
		out := runRoot(t, app, args...)
		if strings.Contains(out, "\x1b") {
			t.Fatalf("rsx %v: ANSI with NO_COLOR=1: %q", args, out)
		}
		if strings.TrimSpace(out) == "" {
			t.Fatalf("rsx %v: empty human output", args)
		}
	}
}

func TestExplainDocumentFormats(t *testing.T) {
	app := isolatedApp(t)
	result := model.AnalysisResult{}
	result.Policy.Vetoes = []string{"archived"}
	result.Summary.Deterministic = "bad"

	root := newTestRoot(app)
	cmd, _, err := root.Cmd.Find([]string{"explain"})
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.ParseFlags([]string{"--format", "json"}); err != nil {
		t.Fatal(err)
	}
	out := new(bytes.Buffer)
	cmd.SetOut(out)
	doc := explainDoc{Analysis: result, Vetoes: nonNil(result.Policy.Vetoes), Thresholds: nonNil(nil), Explanation: "bad"}
	if err := app.emit(cmd, doc, func() string { return "human" }); err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("explain json: %v\n%q", err, out.String())
	}
	if got["thresholds"] == nil || got["vetoes"] == nil {
		t.Fatalf("missing keys: %v", got)
	}
	if h := explainHuman(app, result); !strings.Contains(h, "veto: archived") {
		t.Fatalf("human view lost the veto: %q", h)
	}
}
