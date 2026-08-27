package github

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	xrr "hop.top/xrr"
	xrrhttp "hop.top/xrr/adapters/http"

	"hop.top/rsx/internal/collect"
	"hop.top/rsx/internal/model"
)

// cassetteTransport routes every request through an xrr session at the
// Client's single HTTP seam. Record mode performs the real call and
// persists it; replay mode serves the committed cassette and never
// touches the network.
type cassetteTransport struct {
	session *xrr.FileSession
	adapter *xrrhttp.Adapter
	real    http.RoundTripper
}

func (t *cassetteTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	req := &xrrhttp.Request{Method: r.Method, URL: r.URL.String()}
	resp, err := t.session.Record(r.Context(), t.adapter, req, func() (xrr.Response, error) {
		real, err := t.real.RoundTrip(r)
		if err != nil {
			return nil, err
		}
		defer real.Body.Close()
		body, err := io.ReadAll(real.Body)
		if err != nil {
			return nil, err
		}
		headers := map[string]string{}
		for _, k := range []string{"Content-Type", "X-Ratelimit-Remaining"} {
			if v := real.Header.Get(k); v != "" {
				headers[k] = v
			}
		}
		return &xrrhttp.Response{Status: real.StatusCode, Headers: headers, Body: string(body)}, nil
	})
	if err != nil {
		return nil, err
	}
	return toHTTPResponse(resp)
}

// toHTTPResponse converts either the typed response (record mode) or
// the RawResponse payload (replay mode) back into an *http.Response.
func toHTTPResponse(resp xrr.Response) (*http.Response, error) {
	var status int
	headers := map[string]string{}
	var body string

	switch typed := resp.(type) {
	case *xrrhttp.Response:
		status, headers, body = typed.Status, typed.Headers, typed.Body
	case *xrr.RawResponse:
		status = payloadInt(typed.Payload["status"])
		body, _ = typed.Payload["body"].(string)
		if h, ok := typed.Payload["headers"].(map[string]any); ok {
			for k, v := range h {
				if s, ok := v.(string); ok {
					headers[k] = s
				}
			}
		}
	default:
		return nil, fmt.Errorf("unexpected xrr response type %T", resp)
	}

	header := http.Header{}
	for k, v := range headers {
		header.Set(k, v)
	}
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Header:     header,
		Body:       io.NopCloser(strings.NewReader(body)),
	}, nil
}

func payloadInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	}
	return 0
}

// newCassetteClient returns a Client backed by the committed cassettes.
// Re-record against the live API with XRR_MODE=record. The client is
// deliberately tokenless so no credential can reach a cassette.
func newCassetteClient(t *testing.T) *Client {
	t.Helper()
	mode := xrr.ModeReplay
	if os.Getenv("XRR_MODE") == string(xrr.ModeRecord) {
		mode = xrr.ModeRecord
	}
	transport := &cassetteTransport{
		session: xrr.NewSession(mode, xrr.NewFileCassette("cassettes")),
		adapter: xrrhttp.NewAdapter(),
		real:    http.DefaultTransport,
	}
	return NewWithHTTPClient("", &http.Client{Transport: transport})
}

func TestCollectCassette(t *testing.T) {
	c := newCassetteClient(t)

	result, err := c.Collect(context.Background(), "spf13", "cobra")
	if err != nil {
		t.Fatalf("Collect failed: %v", err)
	}

	if result.Repo.Owner != "spf13" || result.Repo.Name != "cobra" {
		t.Fatalf("unexpected repo identity: %s/%s", result.Repo.Owner, result.Repo.Name)
	}
	if result.Repo.URL != "https://github.com/spf13/cobra" {
		t.Fatalf("unexpected repo URL: %s", result.Repo.URL)
	}
	if result.Activity.Stars == 0 {
		t.Fatal("expected recorded star count, got 0")
	}
	if result.Community.Contributors == 0 {
		t.Fatal("expected recorded contributor count, got 0")
	}
	if result.License.SPDX == "" {
		t.Fatal("expected recorded license")
	}
	// Host-backed signals ride the repohost driver seam; a zero open-PR
	// count means the driver requests missed the cassette.
	if result.Activity.OpenPRs == 0 {
		t.Fatal("expected recorded open PR count, got 0")
	}
	// The advisory fetch must replay as measured; an "unavailable"
	// record here means the request missed the cassette.
	measured := false
	for _, evidence := range result.Evidence {
		if evidence.Key == collect.AdvisoryEvidenceKey && strings.Contains(evidence.Value, "checked") {
			measured = true
		}
	}
	if !measured {
		t.Fatal("expected measured advisory evidence from cassette")
	}
}

// TestCollectCassetteEvidenceHonesty proves the GitHub enrichment
// path emits provenance for its signals: derived stand-ins are
// proxy-marked with lowered confidence and a spelled-out derivation,
// measured values carry their endpoint, and every row is timestamped.
func TestCollectCassetteEvidenceHonesty(t *testing.T) {
	c := newCassetteClient(t)

	result, err := c.Collect(context.Background(), "spf13", "cobra")
	if err != nil {
		t.Fatalf("Collect failed: %v", err)
	}

	byKey := map[string]model.Evidence{}
	for _, ev := range result.Evidence {
		if ev.ObservedAt == nil || ev.ObservedAt.IsZero() {
			t.Fatalf("evidence %q missing ObservedAt", ev.Key)
		}
		if ev.Source == "" {
			t.Fatalf("evidence %q missing source", ev.Key)
		}
		byKey[ev.Key] = ev
	}

	for _, proxyKey := range []string{"active_maintainers", "bus_factor_proxy", "dependents_count", "has_signed_releases"} {
		ev, ok := byKey[proxyKey]
		if !ok {
			t.Fatalf("expected proxy evidence for %q", proxyKey)
		}
		if !ev.Proxy {
			t.Fatalf("%q is derived, must be proxy-marked: %+v", proxyKey, ev)
		}
		if ev.Method == "" {
			t.Fatalf("%q proxy evidence must spell out its derivation", proxyKey)
		}
		if ev.Confidence > 0.5 {
			t.Fatalf("%q proxy evidence must carry lowered confidence, got %v", proxyKey, ev.Confidence)
		}
	}

	stars, ok := byKey["stars"]
	if !ok {
		t.Fatal("expected stars evidence")
	}
	if stars.Proxy || stars.Confidence != 1 {
		t.Fatalf("stars is measured at full confidence, got %+v", stars)
	}

	contributors, ok := byKey["contributors"]
	if !ok {
		t.Fatal("expected contributors evidence")
	}
	if !strings.Contains(contributors.SampleWindow, "100") {
		t.Fatalf("contributors evidence must declare its 100-sample window, got %q", contributors.SampleWindow)
	}
}
