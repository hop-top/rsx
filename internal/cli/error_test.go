package cli

import (
	"errors"
	"fmt"
	"testing"

	"hop.top/kit/go/console/cli"
	"hop.top/kit/go/console/output"
	"hop.top/rsx/internal/collect"
)

func TestExitCode(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"nil error", nil, 0},
		{"plain error defaults to 1", errors.New("boom"), 1},
		{
			"envelope carries its exit code",
			output.UsageError("bad flags"),
			2,
		},
		{
			"wrapped envelope still found",
			fmt.Errorf("outer: %w", output.UsageError("bad flags")),
			2,
		},
		{
			"envelope with zero exit code defaults to 1",
			&output.Error{Code: output.CodeGeneric, Message: "x"},
			1,
		},
		{
			"auth error maps to 5",
			&collect.AuthError{URL: "https://api.github.com/x", StatusCode: 401},
			5,
		},
		{
			"wrapped auth error maps to 5",
			fmt.Errorf("collect: %w", &collect.AuthError{URL: "u", StatusCode: 403}),
			5,
		},
		{"coded auth error maps to 5", NewAuthError("token rejected"), 5},
		{"coded not-found maps to 3", NewNotFoundError("no such repo"), 3},
		{"coded conflict maps to 4", NewConflictError("already exists"), 4},
		{
			// Shape kit's RunE middleware hands back for coded errors.
			"kit middleware envelope carries the coded exit",
			&output.Error{Code: output.CodeUnauthorized, Message: "boom", ExitCode: int(cli.ExitAuth)},
			5,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := exitCode(tt.err); got != tt.want {
				t.Fatalf("exitCode(%v) = %d, want %d", tt.err, got, tt.want)
			}
		})
	}
}
