package cli

import (
	"testing"

	"hop.top/rsx/internal/config"
)

func TestRootCommandShape(t *testing.T) {
	app := &App{Config: config.Default()}
	root := newTestRoot(app)

	if root.Cmd.Use != "rsx" {
		t.Fatalf("expected root use rsx, got %q", root.Cmd.Use)
	}

	want := []string{"analyze", "audit", "explain", "browse", "compare", "policy", "config", "version", "licensed", "serve"}
	for _, name := range want {
		if _, _, err := root.Cmd.Find([]string{name}); err != nil {
			t.Fatalf("expected command %q: %v", name, err)
		}
	}

	for _, flag := range []string{"mode", "policy-profile", "refresh", "json", "markdown", "details"} {
		if root.Cmd.Flags().Lookup(flag) == nil {
			t.Fatalf("missing root shorthand flag %q", flag)
		}
	}
}
