# Sources

- GitHub REST API — repository metadata, contributors, releases,
  content probes (changelog, security policy, workflows), and
  published repository security advisories (the vulnerability counts:
  published, non-withdrawn advisories by severity; tokenless for
  public repositories).
- Repohost drivers (GitHub, GitLab) — portable signals: repository
  metadata, pull requests, issues. Non-GitHub hosts carry no advisory
  source; vulnerability counts stay zero and the evidence marks
  advisories as unavailable.
- OpenSSF Scorecard — security checks via the `scorecard` CLI when
  installed (deep mode only).

Every analysis carries a `security_advisories` evidence record:
`checked: N critical, M high` when the advisory endpoint was measured,
`unavailable` when it failed or no source exists for the host. Zero
counts are only trustworthy alongside a `checked` record.
