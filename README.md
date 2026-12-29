# stargazer-log

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="internal/brand/assets/logo.svg">
  <img src="internal/brand/assets/logo-light.svg" alt="stargazer-log" width="300">
</picture>

A small self-hosted dashboard that answers one question about a GitHub
account's public repositories: **who starred what, and when**. GitHub shows
you a repo's stargazers but no dates, and shows you nothing across all your
repos at once; stargazer-log sweeps the GitHub API once, keeps the census,
and renders the fleet-wide history: the newest star events in one feed, the
per-repository rollup beside GitHub's own counts, and the totals that answer
"is anyone watching".

Scaffolded from [go-service-template](https://github.com/LarsArtmann/go-service-template)
(the go-appkit preset spine), so it inherits the fleet's production posture:
graceful drain, health + dashboard, pretty error pages, sd_notify, an
env-switched otel/security/realtime leg set, nix packaging, OCI images.

## Quick start

```bash
# a token raises the API budget from 60 to 5,000 requests per hour;
# GITHUB_TOKEN and GH_TOKEN both work (`gh auth token` prints one)
export GITHUB_TOKEN=$(gh auth token)

go run ./cmd/stargazer-log serve
# → http://127.0.0.1:8080
```

The first page render sweeps GitHub (about a hundred requests for a
hundred-repo fleet, bounded-concurrent), then serves the census behind its
TTL — re-sweeps happen only when the data is stale, and the ETag cache makes
them mostly free (304s do not count against the budget). Without a token the
service still runs; the dashboard tells you exactly what the missing token
costs and how to fix it.

## What you get

- **Dashboard** (`GET /{$}`): four stat tiles (stars, stargazers,
  repositories, latest star), the newest 100 star events with relative
  timestamps and links to people and repos, and the per-repository rollup —
  GitHub's own star count beside the sweep's events, latest star, and the
  stargazer list. "Sweep again" forces a fresh census.
- **Census API** (`GET /api/stars`): the whole census as JSON, ETag-cached.
- **Sweep command** (`POST /api/sweeps`, body `{}`): force a sweep now and
  answer the fresh census.
- **The preset spine**: `/healthz`, `/readyz`, `/version`, `/api/status`,
  the health dashboard at `/health`, pretty 404s, and the stamped build
  version on every surface.

## Configuration

Everything is env-driven (flag > env > default via the config module):

| Variable                                | Default       | Meaning                                                               |
| --------------------------------------- | ------------- | --------------------------------------------------------------------- |
| `APP_ADDR`                              | `:8080`       | listen address                                                        |
| `APP_GITHUB_OWNER`                      | `LarsArtmann` | the account whose public repositories the dashboard sweeps            |
| `APP_STARS_TTL`                         | `10m`         | how long a served census stays fresh before the next render re-sweeps |
| `GITHUB_TOKEN`                          | —             | personal access token; without one GitHub allows 60 requests/hour     |
| `APP_LOG_LEVEL`                         | `info`        | log level                                                             |
| `APP_LOG_FORMAT`                        | `auto`        | `text`, `json`, or `auto` (json unless stderr is a terminal)          |
| `APP_METRICS_USER` / `APP_METRICS_PASS` | —             | mount Basic-Auth'd `/metrics` when both are set                       |

The preset legs (otel, security profile, realtime) keep their template
grammar: `APPKIT_*` env vars, fail-fast on invalid values.

## Development

```bash
buildflow --build-mode dev   # the gate: build, race tests, lint, nix, docs
go tool templ generate       # regenerate views/ after editing *.templ
nix build .#stargazer-log    # the flake-built binary, brand-stamped
scripts/probe.sh result/bin/stargazer-log   # endpoint + drain probe
```

The foundation is a deliberate decision record: see
[STACK.md](STACK.md) for every dependency's why-this-not-that, and
[docs/DOMAIN_LANGUAGE.md](docs/DOMAIN_LANGUAGE.md) for the vocabulary
(census, sweep, fleet) the code speaks.

## License

MIT
