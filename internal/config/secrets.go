package config

import (
	"path/filepath"

	"hop.top/kit/go/core/xdg"
	"hop.top/kit/go/storage/secret"
	"hop.top/kit/go/storage/secret/composite"
	"hop.top/kit/go/storage/secret/file"
)

// OpenSecrets opens the secret store described by cfg.Secrets.
//
// The plain "env" backend is read-only (its Set returns
// ErrNotSupported), which made `rsx config set github_token` fail and
// `rsx config init` drop token writes. To keep env tokens working
// while making writes persist, the default backend ("env" or unset)
// opens a layered store:
//
//   - env (read-only, consulted first): environment variables stay
//     authoritative for reads, so GITHUB_TOKEN et al. behave exactly
//     as before and override stored values — same precedence gh gives
//     GH_TOKEN.
//   - file (writable): writes land as 0600 files under
//     <rsx config dir>/secrets, or cfg.Secrets.Dir when set.
//
// An explicit "file" backend uses only the file store. Any other
// explicit backend goes through secret.Open and must be compiled in.
func OpenSecrets(cfg Config) (secret.MutableStore, error) {
	sc := cfg.Secrets
	switch sc.Backend {
	case "", "env":
		env, err := secret.Open(secret.Config{Backend: "env", Prefix: sc.Prefix})
		if err != nil {
			return nil, err
		}
		return composite.New(
			composite.Member{Name: "env", Store: env, RO: true},
			composite.Member{Name: "file", Store: file.New(secretsDir(sc), nil)},
		), nil
	case "file":
		return file.New(secretsDir(sc), nil), nil
	default:
		return secret.Open(sc)
	}
}

// secretsDir resolves the on-disk secret directory: cfg.Secrets.Dir
// when set, else <rsx config dir>/secrets.
func secretsDir(sc secret.Config) string {
	if sc.Dir != "" {
		return sc.Dir
	}
	userPath, _ := xdg.ConfigDir("rsx")
	return filepath.Join(userPath, "secrets")
}
