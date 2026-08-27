package collect

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type stubRoundTripper func(*http.Request) (*http.Response, error)

func (f stubRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func stubResponse(status int, header http.Header) *http.Response {
	if header == nil {
		header = http.Header{}
	}
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Header:     header,
		Body:       io.NopCloser(strings.NewReader("{}")),
	}
}

func roundTrip(t *testing.T, rt http.RoundTripper) (*http.Response, error) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "https://host.example/api/v4/projects", nil)
	return rt.RoundTrip(req)
}

func TestAuthTransportClassifies401(t *testing.T) {
	rt := NewAuthTransport(stubRoundTripper(func(*http.Request) (*http.Response, error) {
		return stubResponse(http.StatusUnauthorized, nil), nil
	}), "gitlab", true)

	_, err := roundTrip(t, rt)

	var authErr *AuthError
	if !errors.As(err, &authErr) {
		t.Fatalf("expected *AuthError, got %T: %v", err, err)
	}
	if authErr.Provider != "gitlab" || authErr.StatusCode != http.StatusUnauthorized || !authErr.TokenPresent {
		t.Fatalf("unexpected auth error: %+v", authErr)
	}
}

func TestAuthTransportClassifies403(t *testing.T) {
	rt := NewAuthTransport(stubRoundTripper(func(*http.Request) (*http.Response, error) {
		return stubResponse(http.StatusForbidden, nil), nil
	}), "github", false)

	_, err := roundTrip(t, rt)

	var authErr *AuthError
	if !errors.As(err, &authErr) {
		t.Fatalf("expected *AuthError, got %T: %v", err, err)
	}
}

func TestAuthTransportPassesRateLimited403(t *testing.T) {
	header := http.Header{}
	header.Set("X-Ratelimit-Remaining", "0")
	rt := NewAuthTransport(stubRoundTripper(func(*http.Request) (*http.Response, error) {
		return stubResponse(http.StatusForbidden, header), nil
	}), "github", false)

	resp, err := roundTrip(t, rt)
	if err != nil {
		t.Fatalf("rate-limited 403 must pass through, got %v", err)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 passthrough, got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

func TestAuthTransportPassesSuccess(t *testing.T) {
	rt := NewAuthTransport(stubRoundTripper(func(*http.Request) (*http.Response, error) {
		return stubResponse(http.StatusOK, nil), nil
	}), "github", false)

	resp, err := roundTrip(t, rt)
	if err != nil {
		t.Fatalf("expected passthrough, got %v", err)
	}
	_ = resp.Body.Close()
}

func TestAuthErrorMessagesDefaultToGitHub(t *testing.T) {
	err := &AuthError{StatusCode: 401, URL: "https://api.github.com/repos/o/r"}
	if !strings.Contains(err.Error(), "github auth failed") {
		t.Fatalf("expected github phrasing, got %q", err.Error())
	}
}

func TestAuthErrorEnvelopePerProvider(t *testing.T) {
	gh := (&AuthError{StatusCode: 403, URL: "u"}).AsCLIError()
	if gh.Code != "UNAUTHORIZED" || gh.ExitCode != 5 {
		t.Fatalf("unexpected github envelope: %+v", gh)
	}
	if !strings.Contains(gh.SuggestedFix, "rsx config set github_token") {
		t.Fatalf("expected github fix, got %q", gh.SuggestedFix)
	}

	gl := (&AuthError{Provider: "gitlab", StatusCode: 401, URL: "u", TokenPresent: true}).AsCLIError()
	if gl.Code != "UNAUTHORIZED" || gl.ExitCode != 5 {
		t.Fatalf("unexpected gitlab envelope: %+v", gl)
	}
	if !strings.Contains(gl.SuggestedFix, "GITLAB_TOKEN") {
		t.Fatalf("expected gitlab fix, got %q", gl.SuggestedFix)
	}
	if !strings.Contains(gl.Cause, "GitLab") {
		t.Fatalf("expected gitlab cause, got %q", gl.Cause)
	}
}

func TestIsAuthError(t *testing.T) {
	if IsAuthError(nil) {
		t.Fatal("nil must not classify as auth error")
	}
	if !IsAuthError(&AuthError{}) {
		t.Fatal("expected auth error detection")
	}
	wrapped := errors.New("wrapped")
	if IsAuthError(wrapped) {
		t.Fatal("plain error must not classify as auth error")
	}
}
