package collect

import "hop.top/rsx/internal/model"

// AdvisoryEvidenceKey identifies the evidence record describing how
// vulnerability counts were obtained. Exactly one such record exists
// per analysis: either a measured "checked: N critical, M high" from
// an enricher, or the "unavailable" fallback below. Zero counts
// without this record would be indistinguishable from a measured
// clean result.
const AdvisoryEvidenceKey = "security_advisories"

// ensureAdvisoryEvidence appends the "unavailable" advisory record
// when no enricher measured advisories — hosts without an advisory
// source must say so instead of implying a clean scan.
func ensureAdvisoryEvidence(result *model.AnalysisResult) {
	for _, evidence := range result.Evidence {
		if evidence.Key == AdvisoryEvidenceKey {
			return
		}
	}
	observed := result.ObservedAt
	result.Evidence = append(result.Evidence, model.Evidence{
		Type:       "advisories",
		Key:        AdvisoryEvidenceKey,
		Value:      "unavailable",
		Source:     "none",
		Method:     "no advisory source on this host",
		Confidence: 0,
		ObservedAt: &observed,
	})
}
