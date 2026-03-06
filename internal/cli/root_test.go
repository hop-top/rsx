package cli

import (
	"testing"

	"hop.top/rsx/internal/config"
)

func TestRootCommandShape(t *testing.T) {
	app := &App{Config: config.Default()}
	cmd := newRootCmdWithApp(app)

	if cmd.Use != "rsx" {
		t.Fatalf("expected root use rsx, got %q", cmd.Use)
	}

	want := []string{"analyze", "audit", "explain", "browse", "compare", "policy", "config"}
	for _, name := range want {
		if _, _, err := cmd.Find([]string{name}); err != nil {
			t.Fatalf("expected command %q: %v", name, err)
		}
	}

	for _, flag := range []string{"mode", "policy", "refresh", "json", "markdown", "details"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Fatalf("missing root shorthand flag %q", flag)
		}
	}
}
