# rsx Cheatsheet — Dependency Vetting (Human)

Quick reference for daily dep vetting. Scannable in 30 seconds.

---

## Before Adding Any Dependency

```bash
rsx analyze <owner/repo>           # vet before you add
rsx explain <owner/repo>           # understand why it passed/failed
```

Config: `rsx config init`

---

## Analyze a Repo

```bash
rsx analyze expressjs/express
rsx analyze https://github.com/expressjs/express
rsx analyze expressjs/express --mode deep       # thorough signal collection
rsx analyze expressjs/express --markdown        # shareable report
rsx analyze expressjs/express --refresh         # bypass cached result
```

---

## Compare Candidates

```bash
rsx compare fastify/fastify expressjs/express
rsx compare fastify/fastify expressjs/express koajs/koa   # 3-way
```

---

## Audit Local Project

Reads `package.json`, `go.mod`, `requirements.txt`, etc.

```bash
rsx audit                          # current directory
rsx audit ./path/to/project
rsx audit --format json            # machine-readable (or yaml)
```

---

## Explain & Policy

```bash
rsx explain <owner/repo>           # why it passed, failed, or is risky
rsx policy test <owner/repo>       # run policy gate explicitly
rsx policy test ./path             # against local manifest
```

---

## Policy Profiles

| Profile | Use case |
|---------|----------|
| `balanced` (default) | everyday vetting |
| `commercial` | license matters (production products) |
| `strict-security` | security-sensitive paths |

```bash
rsx analyze <owner/repo> --policy-profile commercial
rsx analyze <owner/repo> --policy-profile strict-security
```

---

## Browse Cached Results

```bash
rsx browse                         # TUI over past analyses
```

---

## Score Cheat-Sheet

| Score | Meaning |
|-------|---------|
| 8–10 | healthy — proceed |
| 5–7 | caution — review evidence |
| < 5 | risky — consider alternatives |
| Fail | blocked by policy |

Categories scored: `security`, `maintenance`, `activity`, `adoption`,
`community`, `docs`, `license`, `release_hygiene`

---

## Output Flags

```bash
--format     json|yaml|table output, on every command (--json = --format json)
--markdown   markdown report (paste into PR/issue)
--details    full per-repo breakdown (multi-repo analyze)
--refresh    bypass cache and re-fetch
--mode deep  deeper signal collection (slower)
```

---

## Common Tips and Failure Modes

| Symptom | Fix |
|---------|-----|
| Stale result | `--refresh` to bypass cache |
| Unresolved audit dep | network issue or private registry; check manually |
| Wrong license verdict | use `--policy-profile commercial` for stricter license check |
| Need more detail | `rsx explain` or `--mode deep` |
| Choosing between two libs | `rsx compare <a> <b>` |
