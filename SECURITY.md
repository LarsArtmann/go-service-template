# Security Policy

## Supported Versions

| Version        | Supported  |
| -------------- | ---------- |
| Latest release | ✅ Current |

Only the latest release receives security fixes. Please update to the latest
version before reporting issues found in older releases.

## Reporting a Vulnerability

Please do **not** open public issues for security problems. Report privately instead:

- **GitHub Security Advisory**: https://github.com/LarsArtmann/go-service-template/security/advisories/new

### What to include

- Vulnerability type and severity
- Steps to reproduce
- Potential impact
- Proof of concept (if available)

### Response commitments

| Phase            | Timeline                    |
| ---------------- | --------------------------- |
| Initial response | Within 48 hours             |
| Triage           | Within 72 hours             |
| Disclosure       | Coordinated, within 90 days |

## Security Practices

- Every change passes the owner's local gate (`buildflow --build-mode dev`:
  workspace build, race and coverage tests, Nix build and flake checks,
  formatters, docs gates; golangci-lint runs there too, but its findings are
  warning-severity and do not fail the default gate) and CI
  (`.github/workflows/ci.yml`: build/vet/test including the `-tags events`
  leg, the gating `golangci-lint run ./...`, the templ regen drift check,
  the OCI image build and boot, the full-history secret scan, and every flake
  check). This is a solo-owner archetype — there is no external review step,
  and the policy says so rather than implying one.
- Dependency updates ride Dependabot (gomod + GitHub Actions) once the repo
  is pushed, except `templ`, the `go-appkit` modules and the otel modules
  they carry (`.github/dependabot.yml` ignore list): those move by hand
  through the stamp ritual (regenerate views, recompute `vendorHash`, keep
  the preset tuple together). Nix flake inputs ride the appkit train ritual.
- No secret is committed; `.gitignore` carries the fleet's secret patterns
  (`*.pem`, `*.key`, `.env*`). Every push and pull request runs a full-history
  gitleaks scan in CI (`.github/workflows/ci.yml` `secrets` job: pinned
  gitleaks v8.30.1, `gitleaks git . -v --redact`); locally the same scan is
  on demand with `buildflow -s gitleaks` (BuildFlow skips gitleaks in pipeline
  modes).

---

_Maintained with [securitymd](https://github.com/LarsArtmann/securitymd). Last updated: 2026-12-31._
