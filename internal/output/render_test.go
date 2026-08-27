package output

import (
	"strings"
	"testing"

	"hop.top/kit/go/console/tui/styles"
	"hop.top/rsx/internal/model"
)

func TestComparePrettyRendersCrossHostCaveat(t *testing.T) {
	result := model.CompareResult{
		Profile:   "balanced",
		CrossHost: true,
		Results: []model.AnalysisResult{
			{Repo: model.RepoRef{Owner: "foo", Name: "bar", URL: "https://github.com/foo/bar"}},
			{Repo: model.RepoRef{Owner: "grp", Name: "proj", URL: "https://gitlab.com/grp/proj"}},
		},
	}

	rendered := ComparePretty(result, styles.Styles{})
	if !strings.Contains(rendered, "not comparable across hosts") {
		t.Fatalf("expected cross-host caveat line, got:\n%s", rendered)
	}
}

func TestComparePrettySameHostOmitsCaveat(t *testing.T) {
	result := model.CompareResult{
		Profile: "balanced",
		Results: []model.AnalysisResult{
			{Repo: model.RepoRef{Owner: "foo", Name: "bar", URL: "https://github.com/foo/bar"}},
			{Repo: model.RepoRef{Owner: "foo", Name: "baz", URL: "https://github.com/foo/baz"}},
		},
	}

	rendered := ComparePretty(result, styles.Styles{})
	if strings.Contains(rendered, "not comparable across hosts") {
		t.Fatalf("expected no caveat line for same-host comparison, got:\n%s", rendered)
	}
}
