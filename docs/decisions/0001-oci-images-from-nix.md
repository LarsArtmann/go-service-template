# ADR 0001: OCI images come from Nix, there is no Dockerfile

- Status: accepted 2026-11-22 (Dockerfile removed), recorded 2026-12-03
- Scope: every image this archetype produces, for the archetype and for
  adopters unless they write their own ADR that supersedes this one

## Context

The archetype shipped a `Dockerfile` until 2026-11-22. It built the same
binary the flake builds, through a second toolchain that duplicated what
`flake.nix` already knew: the Go toolchain and its hash, the module graph
and its `vendorHash`, the cacert bundle, the `ldflags` version stamp, the
non-root user and the exposed port. Two build paths meant two places to
bump, two places to get the posture wrong, and a daemon requirement on
every machine and CI runner that wanted an image.

The service binary is already built by the go-standard `container` option
(nix2container) wired through the composite flakeModule. That option
produces an OCI layout with no daemon at all.

## Decision

OCI images are assembled by the flake, directly from the same derivation
as the binary. No `Dockerfile` exists in the repo, and the BuildFlow
`error_rules` in `.buildflow.yml` refuse one (`no-dockerfile`), so a
planted Dockerfile fails the gate instead of silently becoming a second
build path.

The posture the Dockerfile had is kept and asserted, not assumed:

| Posture       | Value                                           | Asserted by                                               |
| ------------- | ----------------------------------------------- | --------------------------------------------------------- |
| User          | `65532:65532` (non-root)                        | `checks.<system>.container-structure`                     |
| Entrypoint    | `/bin/stargazer-log serve`                                | `checks.<system>.container-structure`                     |
| Port          | `8080/tcp`                                      | `checks.<system>.container-structure`                     |
| CA bundle     | cacert included                                 | `checks.<system>.container-structure`                     |
| Version stamp | git rev via `ldflags` `-X internal/app.Version` | CI image smoke asserts `/version` equals the checkout rev |
| Graceful stop | SIGTERM, five drain phases                      | `scripts/image-smoke.sh` greps the logs                   |
| Tag           | content hash of the store path                  | reproducibility proof (identical inputs, identical tag)   |

Outputs: `packages.stargazer-log-image`, `apps.stargazer-log-image-load` (into a local docker
or podman), `apps.stargazer-log-image-push` (skopeo to GHCR), and the checks above
plus `image-smoke-archive`.

## Consequences

- One toolchain, one posture, one place to bump. A Go floor bump or a
  module bump changes `flake.nix`, `vendorHash.nix` or `goTarballHash.nix`
  and nothing else.
- Images build with no daemon: on dev machines, in CI, in sandboxes. The
  dev-machine proof uses rootless podman only to boot the finished layout.
- The version stamp rides `ldflags` in the flake, not a Docker build arg,
  so the same stamp serves the bare binary and the image.
- The image is bit-reproducible; a content-hash tag is meaningful.
- Costs: building an image requires Nix (an adopter without Nix cannot
  build the image at all), and loading into docker needs a conversion step
  (`image-smoke.sh` turns the OCI layout into a docker archive with skopeo,
  because docker does not apply the tag of a tarred OCI layout).
- `.dockerignore` is gone: it was inert without a Dockerfile.

## Alternatives considered

- **Keep the Dockerfile and generate it from the flake.** Still two build
  paths, plus a generator to keep in sync. Rejected.
- **Dockerfile only, no Nix image.** A daemon on every builder, a second
  copy of every pin, and no reproducibility proof. This is what the repo
  had; the duplicate posture was the reason it changed. Rejected.
- **ko, buildpacks or another image builder.** Each adds a tool whose
  toolchain and posture live outside `flake.nix`; none gives a content-hash
  tag over the same store path as the binary. Rejected for this archetype.

## What would reopen it

- A deploy target that cannot run an OCI layout or a converted docker
  archive (none known).
- A requirement for multi-stage builds with build-time secrets or layers
  the `container` option cannot express, and no Nix-side equivalent.
- A decision in the fleet to drop Nix as the build system.

Any of these reopens the decision by superseding this ADR with a new one;
a Dockerfile is not added back quietly.
