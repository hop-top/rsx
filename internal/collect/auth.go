package collect

import (
	"errors"
	"fmt"
	"net/http"

	"hop.top/kit/go/console/output"
)

// AuthError marks a request the repo host rejected as unauthenticated
// or unauthorized (401, or a non-rate-limit 403). It aborts collection
// instead of degrading results: a rejected token fails every request,
// so partial data would silently skew scores.
type AuthError struct {
	// Provider is the repohost driver name ("github", "gitlab").
	// Empty means "github" for compatibility with pre-multi-host
	// callers.
	Provider     string
	URL          string
	StatusCode   int
	TokenPresent bool
}

func (e *AuthError) provider() string {
	if e.Provider == "" {
		return "github"
	}
	return e.Provider
}

func (e *AuthError) Error() string {
	if e.TokenPresent {
		return fmt.Sprintf("%s auth failed (HTTP %d) for %s: stored token rejected", e.provider(), e.StatusCode, e.URL)
	}
	return fmt.Sprintf("%s auth failed (HTTP %d) for %s: no token configured", e.provider(), e.StatusCode, e.URL)
}

func (e *AuthError) AsCLIError() *output.Error {
	var cause, fix string
	switch e.provider() {
	case "gitlab":
		cause = "GitLab rejected the request; the configured token is likely missing, expired, or revoked"
		fix = "set the GITLAB_TOKEN environment variable to a valid GitLab token"
		if e.TokenPresent {
			fix = "refresh the GITLAB_TOKEN environment variable with a valid GitLab token"
		}
	default:
		cause = "GitHub rejected the request; the stored token is likely missing, expired, or revoked"
		fix = `store a token: rsx config set github_token "$(gh auth token)"`
		if e.TokenPresent {
			fix = `refresh the token: rsx config set github_token "$(gh auth token)" ` +
				`(a GITHUB_TOKEN environment variable overrides the stored token; refresh it instead if set)`
		}
	}
	return &output.Error{
		Code:         output.CodeUnauthorized,
		Message:      e.Error(),
		ExitCode:     5,
		Cause:        cause,
		SuggestedFix: fix,
	}
}

// IsAuthError reports whether err wraps an *AuthError.
func IsAuthError(err error) bool {
	var authErr *AuthError
	return errors.As(err, &authErr)
}

// AuthFromResponse classifies an HTTP response as an auth rejection:
// 401 always, 403 unless the rate-limit header shows quota exhaustion
// (GitHub signals rate limiting with X-Ratelimit-Remaining: 0, which
// is a quota problem, not a credential problem). Returns nil when the
// response is not an auth rejection.
func AuthFromResponse(resp *http.Response, url, provider string, tokenPresent bool) *AuthError {
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
	case resp.StatusCode == http.StatusForbidden && !rateLimited(resp):
	default:
		return nil
	}
	return &AuthError{
		Provider:     provider,
		URL:          url,
		StatusCode:   resp.StatusCode,
		TokenPresent: tokenPresent,
	}
}

// rateLimited reports whether a 403 came from rate limiting rather
// than a bad credential.
func rateLimited(resp *http.Response) bool {
	return resp.Header.Get("X-Ratelimit-Remaining") == "0"
}

// authTransport fails 401/non-rate-limit-403 responses as *AuthError
// transport errors. Driver SDKs swallow HTTP status codes when they
// wrap errors; classifying at the transport keeps the typed auth
// contract intact for every repohost driver sharing the client.
type authTransport struct {
	base         http.RoundTripper
	provider     string
	tokenPresent bool
}

// NewAuthTransport wraps base (http.DefaultTransport when nil) with
// auth-rejection classification.
func NewAuthTransport(base http.RoundTripper, provider string, tokenPresent bool) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return &authTransport{base: base, provider: provider, tokenPresent: tokenPresent}
}

func (t *authTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(r)
	if err != nil {
		return nil, err
	}
	if authErr := AuthFromResponse(resp, r.URL.String(), t.provider, t.tokenPresent); authErr != nil {
		_ = resp.Body.Close()
		return nil, authErr
	}
	return resp, nil
}
