package github

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type stubTransport func(*http.Request) (*http.Response, error)

func (f stubTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func stubResponse(status int, body string, header http.Header) *http.Response {
	if header == nil {
		header = http.Header{}
	}
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Header:     header,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func newStubClient(token string, fn stubTransport) *Client {
	return &Client{
		http:  &http.Client{Transport: fn},
		token: token,
	}
}

func TestGetReturnsAuthErrorOn401(t *testing.T) {
	c := newStubClient("stale-token", func(*http.Request) (*http.Response, error) {
		return stubResponse(http.StatusUnauthorized, `{"message":"Bad credentials"}`, nil), nil
	})

	var out repoResponse
	err := c.get(context.Background(), "https://api.github.com/repos/o/r", &out)

	var authErr *AuthError
	if !errors.As(err, &authErr) {
		t.Fatalf("expected *AuthError, got %T: %v", err, err)
	}
	if authErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", authErr.StatusCode)
	}
}

func TestGetReturnsAuthErrorOn403(t *testing.T) {
	c := newStubClient("stale-token", func(*http.Request) (*http.Response, error) {
		return stubResponse(http.StatusForbidden, `{"message":"Forbidden"}`, nil), nil
	})

	var out repoResponse
	err := c.get(context.Background(), "https://api.github.com/repos/o/r", &out)

	var authErr *AuthError
	if !errors.As(err, &authErr) {
		t.Fatalf("expected *AuthError, got %T: %v", err, err)
	}
}

func TestGet403RateLimitIsNotAuthError(t *testing.T) {
	header := http.Header{}
	header.Set("X-Ratelimit-Remaining", "0")
	c := newStubClient("", func(*http.Request) (*http.Response, error) {
		return stubResponse(http.StatusForbidden, `{"message":"API rate limit exceeded"}`, header), nil
	})

	var out repoResponse
	err := c.get(context.Background(), "https://api.github.com/repos/o/r", &out)

	var authErr *AuthError
	if errors.As(err, &authErr) {
		t.Fatalf("rate-limited 403 must not classify as auth error: %v", err)
	}
	var apiErr *httpError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *httpError, got %T: %v", err, err)
	}
}

func TestCollectPropagatesSubFetchAuthError(t *testing.T) {
	c := newStubClient("stale-token", func(r *http.Request) (*http.Response, error) {
		if strings.Contains(r.URL.Path, "/contributors") {
			return stubResponse(http.StatusUnauthorized, `{"message":"Bad credentials"}`, nil), nil
		}
		if strings.HasSuffix(r.URL.Path, "/repos/o/r") {
			return stubResponse(http.StatusOK, `{}`, nil), nil
		}
		return stubResponse(http.StatusOK, `[]`, nil), nil
	})

	_, err := c.Collect(context.Background(), "o", "r")

	var authErr *AuthError
	if !errors.As(err, &authErr) {
		t.Fatalf("expected sub-fetch auth error to propagate, got %T: %v", err, err)
	}
}

func TestAuthErrorRendersCLIEnvelope(t *testing.T) {
	authErr := &AuthError{StatusCode: http.StatusForbidden, URL: "https://api.github.com/repos/o/r"}

	envelope := authErr.AsCLIError()
	if envelope.Code != "UNAUTHORIZED" {
		t.Fatalf("expected UNAUTHORIZED code, got %q", envelope.Code)
	}
	if envelope.ExitCode != 5 {
		t.Fatalf("expected exit code 5, got %d", envelope.ExitCode)
	}
	if !strings.Contains(envelope.SuggestedFix, "rsx config set github_token") {
		t.Fatalf("expected refresh hint in fix, got %q", envelope.SuggestedFix)
	}
}
