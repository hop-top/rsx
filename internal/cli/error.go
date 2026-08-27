package cli

import (
	"errors"

	"hop.top/kit/go/console/cli"
	"hop.top/kit/go/console/output"
)

// CodedError implements the asCLIError interface from kit/cli.
type CodedError struct {
	Code     string
	Message  string
	ExitCode cli.ExitCode
	Cause    string
	Fix      string
}

func (e CodedError) Error() string {
	return e.Message
}

func (e CodedError) AsCLIError() *output.Error {
	return &output.Error{
		Code:         e.Code,
		Message:      e.Message,
		ExitCode:     int(e.ExitCode),
		Cause:        e.Cause,
		SuggestedFix: e.Fix,
	}
}

func NewError(code string, msg string, exit cli.ExitCode) CodedError {
	return CodedError{
		Code:     code,
		Message:  msg,
		ExitCode: exit,
	}
}

func NewNotFoundError(msg string) CodedError {
	return NewError(output.CodeNotFound, msg, cli.ExitNotFound)
}

func NewConflictError(msg string) CodedError {
	return NewError(output.CodeConflict, msg, cli.ExitConflict)
}

func NewAuthError(msg string) CodedError {
	return NewError(output.CodeUnauthorized, msg, cli.ExitAuth)
}

// exitCode extracts the canonical process exit code from err. Kit's
// RunE middleware hands Execute the rendered *output.Error envelope
// (typed errors implementing AsCLIError keep their coded ExitCode), so
// unwrap to the envelope and exit with its code. Unstructured errors —
// cobra parse failures and anything else without an envelope — default
// to the generic 1, mirroring kit's own exitCodeFor.
func exitCode(err error) int {
	if err == nil {
		return int(cli.ExitOK)
	}
	var ce interface{ AsCLIError() *output.Error }
	if errors.As(err, &ce) {
		if out := ce.AsCLIError(); out != nil && out.ExitCode != 0 {
			return out.ExitCode
		}
	}
	return int(cli.ExitError)
}

// newSecretWriteError reports a failed secret-store write. Never
// swallow these: a dropped token that exits 0 leaves the user
// believing it was stored.
func newSecretWriteError(what string, err error) CodedError {
	e := NewError(output.CodeGeneric, "failed to store "+what, cli.ExitError)
	e.Cause = err.Error()
	e.Fix = "check secrets.backend in the rsx config and that the secret directory is writable"
	return e
}
