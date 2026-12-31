# templ-components: utilization review (go-service-template)

| Reviewed        | 2026-12-31 (re-audit; the 2026-11-23 snapshot stays in git history)                                                                                                                                                                 |
| --------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Library         | github.com/larsartmann/templ-components (+ submodules)                                                                                                                                                                              |
| Version audited | v1.30.1 (all six graph modules in lockstep)                                                                                                                                                                                          |
| Template pin    | v1.30.1 direct (root via views/home.templ and views/shell.go; submodules indirect through go-appkit)                                                                                                                                |
| Latest tag      | v1.30.1 (all seven published modules tagged in lockstep)                                                                                                                                                                             |
| Adoption score  | 71/100 (high), Σ = 8.5 of 12 applicable capabilities leveraged (5 fully, 7 partially)                                                                                                                                                |
| Verdict         | Direct and preset-mediated use are both real now: the shell uses layout + display, the preset supplies the dashboard, and v1.30.0 fixed the unstyled standalone error document; the remaining template gap is the Stylesheet delivery (row 44). |
| Consumer HEAD   | go-service-template working tree at 2026-12-31 (HEAD 8400e95 + skills sweep)                                                                                                                                                        |
| Auditor         | Crush, 2026-12-31 re-audit (the 2026-11-23 snapshot was the 21-auditor fan-out; no QC subagent read it)                                                                                                                             |

## Verdict

The 2026-11-23 report said "template-direct usage is exactly zero". That is no
longer true: `views/home.templ:3` imports `templ-components/display` for the
page header and card, and `views/shell.go:12` imports
`templ-components/layout` for `PageProps`; the shell itself comes from
`go-appkit/appshell`. The pin moved from v1.27.2 indirect to v1.30.1 direct
(this session bumped v1.28.0 → v1.30.1). v1.30.0 also closed the report's
top upstream gap: standalone error documents now embed a compiled baseline
stylesheet. The template still does not serve the shell's `/app.css`
(`views/shell.go:21-57`, TODO row 44), so the page renders unstyled until the
stylesheet pipeline lands. Forms, charts/echarts and the visual-test harness
remain app concerns.

## What the template uses today

- **DIRECT, display (2 of 53 components).** `views/home.templ:3` renders
  `display.PageHeader` and `display.Card`. The generated
  `views/home_templ.go:12` carries the same import.
- **DIRECT, layout props.** `views/shell.go:12` imports
  `templ-components/layout` for the `PageProps` hook (favicon, theme color,
  dark theme color); `appshell` owns the frame and its layout.
- **PRESET-MEDIATED, error pages and health dashboard.** The preset mounts the
  error-page spine and `/health` via `go-health-dashboard` v0.15.0, which
  renders templ-components' display/feedback/datastar packages. Runtime
  verified in the 2026-11-23 audit and re-checked by `scripts/probe.sh`
  (`/health` 200, `/nope` 404).
- **PRESET-MEDIATED, error document CSS.** v1.30.0 embeds a compiled stylesheet
  for standalone error documents (`HTMLShell: true` / `WriteNotFound404Document`);
  the preset's fragment 404 path is appkit-owned and still awaits its update.
- **ADOPTION TOOLING.** BuildFlow's `tc css check` runs against this repo and
  currently fails for the missing Tailwind entry (TODO row 44). v1.30.0's
  `tc css sync`/`check` also carries the `go-appkit/appshell` class inventory,
  removing the last blocker for the synced layout.
- **NOT DIRECT.** icons, forms, htmx helpers, charts/echarts, visualtest.

## Capability inventory

| Capability                                                              | Status             | Evidence                                                                                                                                                                                                                                   | Note                                                                                                                      |
| ----------------------------------------------------------------------- | ------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------- |
| Classified error pages (HTML + JSON contract, go-error-family aware)    | Fully leveraged    | preset spine; `scripts/probe.sh` 404/health probes                                                                                                                                                                                         | Every adopter gets family-aware 404/4xx/5xx without template code                                                         |
| Standalone error document shell (doctype, charset, viewport)            | Partially used     | `go-appkit` errorpages still calls the fragment variant; the document variant exists upstream                                                                                                                                              | Upstream appkit should switch the 404 path to the document writer                                                         |
| Error-page CSS delivery                                                 | Partially used     | v1.30.0 embeds the standalone error-document stylesheet; the template's preset still serves the fragment path                                                                                                                               | One upstream appkit call swap brings the CSS to every consumer                                                            |
| icons (typed icon names, RTL, animations)                               | Partially used     | preset error pages + dashboard render icons through the lib                                                                                                                                                                                 | Zero template-authored icons; the brand owns its own SVGs                                                                 |
| Layout shells (Base, Minimal, AppShell, Container, Split, Stack)        | Fully leveraged    | `views/shell.go:12,21-57` builds the `appshell` frame over `layout.PageProps`; `views/home.templ` renders inside it                                                                                                                         | The shell frame is the template's page structure today                                                                    |
| Theming / dark mode                                                     | Fully leveraged    | `appshell` emits the theme bootstrap script; `views/shell.go:60-70` passes the manifest theme colors into `layout.PageProps`                                                                                                                | `@custom-variant dark` arrives with the CSS pipeline                                                                      |
| Display components (Card, StatCard, Table, Badge, 53 total)             | Partially used     | `views/home.templ:3` uses `PageHeader` and `Card` (2 of 53)                                                                                                                                                                                 | A used subset is expected; the rest are adopter UI vocabulary                                                             |
| Feedback components (Spinner, Skeleton, Toast, 15 total)                | Partially used     | dashboard status surface through the preset                                                                                                                                                                                                 | No template-authored feedback surface                                                                                     |
| Forms package (26 controls, DirtyGuard, FilterBar, ValidationSummary)   | Not applicable     | Nothing in the template renders a form                                                                                                                                                                                                      | An archetype has no data-entry surface                                                                                    |
| htmx transport helpers (GlobalErrorHandling, LoadingButton, CSRFToken)  | Not applicable     | `appshell.Config.Runtimes` is `RuntimesNone` at `views/shell.go:26-34`; no htmx runtime is loaded                                                                                                                                           | The shell chooses plain navigation; HTTP-only helpers are adopter UI                                                      |
| datastar module (SDKScript, SSE helpers, LiveRegion)                    | Fully leveraged    | preset dashboard uses datastar; `scripts/probe.sh` proves `/health`                                                                                                                                                                        | Preset-mediated; the template's own shell stays runtime-free                                                              |
| utils foundation (BaseProps, Class/tailwind-merge, ScriptComponent CSP) | Fully leveraged    | every rendered component in the shell and dashboard passes through utils                                                                                                                                                                    | No template-side duplication                                                                                              |
| CSP nonce threading                                                     | Partially used     | `views/shell.go:79-85` wires `security.NonceFromContext` into the shell's Nonce hook and `views/shell.go:87-98` wires CSRF headers; the preset ships no CSP by default                                                                       | Correct wiring exists; strict-CSP adopters still opt in                                                                   |
| charts/echarts opt-in module (EChart, SDKScript)                        | Not applicable     | Absent from go.mod; no chart surface                                                                                                                                                                                                        | Adopter-specific                                                                                                          |
| Component testing utilities (utils/golden, guard tests, visualtest)     | Not applicable     | Template authors zero components                                                                                                                                                                                                            | The library's own goldens/visual suite cover the components                                                               |
| Adoption tooling (`tc css check` / companion inventory)                 | Partially used     | BuildFlow `tc-css-check` runs it and fails on the missing Tailwind entry; v1.30.0 sync/check carries `appshell-classes.txt`                                                                                                                  | TODO row 44 completes the adoption; the inventory blocker is gone                                                         |

## Gaps and opportunities

1. **The shell still links `/app.css` and nothing serves it.** What the lib
   offers: `tc css sync` writes the five library files plus the
   `go-appkit/appshell` class inventory; `tc css check` fails on skew or missing
   wiring. What the template does instead: nothing — no CSS entry, no route,
   no compiled bytes (`views/shell.go:21-57` links the default path). Impact:
   high, every page renders unstyled. Routing: **[TEMPLATE]** (TODO row 44).
   The v1.30.1 bump removes the synced-layout caveat; the remaining work is
   Tailwind v4, embed, route and drift gate.
2. **The preset still serves the 404 as a fragment.** What the lib offers:
   styled standalone error documents since v1.30.0. What the preset does
   instead: `WriteNotFound404` fragment. Impact: medium-high (the most-hit
   error path). Routing: **[PRESET-UPSTREAM]** — one appkit call swap, no
   template change.
3. **The dashboard's CSS falls back to the Play CDN unless the app passes a
   `CSSPath`.** What the lib offers: a compiled stylesheet path hook. What the
   preset does instead: passes no dashboard options. Impact: medium, a
   third-party dependency on every `/health` view. Routing:
   **[PRESET-UPSTREAM]**; the template's own stylesheet (gap 1) supplies one
   half once served.
4. **Forms, charts and visual testing stay out.** They are app concerns and
   would pre-decide transport and styling for every adopter. Routing:
   **[NOT-NOW]**.
5. **A gated UI example is not worth carrying yet.** The `-tags events`
   skeleton is the established pattern for optional weight, but an example
   page rendered without CSS teaches the wrong lesson until gap 1 lands.
   Routing: **[NOT-NOW]**.

## Version currency

Current. The template pins templ-components v1.30.1 directly (root) with the
submodules (`datastar`, `errorpage`, `htmx`, `icons`, `utils`) at v1.30.1
through the graph; latest tag is v1.30.1. The bump from v1.28.0 landed in this
session and was verified with the full race suite (default and `-tags events`),
`golangci-lint`, and a `nix build` with the recorded vendorHash.

## Risks

- **Unstyled shell page (row 44)**: the only user-visible styling gap left in
  the template; it fails `tc css check` today.
- **Fragment 404**: appkit-owned; the lib now ships the styled document the
  preset should call.
- **Play CDN dashboard fallback**: upstream appkit should pass a compiled
  `CSSPath` once the template serves one.
- No deprecated APIs or misuse found in the template's direct usage.

## How to verify

```bash
# Pins: root direct, submodules at the same release
rg -n 'larsartmann/templ-components' /home/lars/projects/go-service-template/go.mod

# Direct template usage today
rg -n 'templ-components' /home/lars/projects/go-service-template -g '*.go' -g '*.templ'

# Shell and page wiring
rg -n 'PageHeader|display.Card' /home/lars/projects/go-service-template/views/home.templ
rg -n 'layout.PageProps|appshell' /home/lars/projects/go-service-template/views/shell.go

# Stylesheet gap (row 44)
nix build .#app --no-link && ./result/bin/app serve &   # GET /app.css -> 404 today
```

## Review history

- 2026-11-23: original 21-auditor snapshot (score 59, indirect v1.27.2).
- 2026-12-31: re-audit after the v1.30.1 bump and the shell/display adoption
  (score 71, direct v1.30.1).
