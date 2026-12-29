<!--
repo: LarsArtmann/go-nix-helpers
title: "go-standard: an OCI-layout smoke output so a consumer without a container daemon can boot its image"
filed: LarsArtmann/go-nix-helpers#13 (https://github.com/LarsArtmann/go-nix-helpers/issues/13)
-->

> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; I picked it from the candidate list on 2026-12-24 and have not read the body yet. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

**TL;DR**: the `container` option emits `<package>-image`, `-image-load`, `-image-push` and `checks.container-structure`. Booting the image needs a daemon, and a dev machine has none, so the one consumer that smoke-tests its image on such a machine builds an OCI layout itself and parses the skopeo path out of the load app's `PATH` export with a `sed`. **Ask: an OCI-layout smoke output as part of the `container` option.**

## What the module ships

`7309f0d`, `modules/go-standard.nix`:

```nix
# :746
# OCI container image (nix2container backend). All outputs are
# Linux-only: packages.<package>-image, apps <package>-image-load /
# <package>-image-push, checks.container-structure.
# :1718
"${containerPackageName}-image-load" = lib.mkDefault {
  type = "app";
  program = lib.getExe containerImage.copyToDockerDaemon;
  meta.description = "Load ${containerImageName} into the local Docker daemon (skopeo — no docker build)";
};
```

`containerSmoke` (`flake.nix:150`) is the flake's own self-hosted check and is not offered to consumers.

## What the consumer rebuilds

LarsArtmann/go-service-template at `0546c14`, `flake.nix:183-225`: a `checks.<system>.image-smoke-archive` derivation that takes the nix-transport skopeo out of the load app, then copies the image into `oci-archive:`:

```nix
# flake.nix:191
# Parse it out of the app's PATH export so this check rides
# whatever skopeo the module chose — and fails loudly the day
# the module stops providing one.
skopeo_nix=$(sed -n 's#^export PATH=".*\(/nix/store/[^/]*-skopeo-[0-9.]*\)/bin.*$#\1/bin/skopeo#p' ${self'.apps.stargazer-log-image-load.program} | head -1)
test -n "$skopeo_nix" || { echo "no nix-transport skopeo found in app-image-load"; exit 1; }
```

`scripts/image-smoke.sh <layout>` then boots that layout with rootless podman or docker and probes the endpoints (proven on podman 2026-11-24 and on docker 2026-11-26).

## Fix

- [ ] In the `container` option, next to `-image-load` and `-image-push`: a `checks.<system>.<package>-image-smoke-archive` build that runs the module's own skopeo into `oci-archive:`, so no consumer parses a `PATH` export.
- [ ] Name it in the `enable` description (`:755-763`) beside load, push and the structure check.

## To verify

The template drops its derivation and its `sed`; `scripts/image-smoke.sh result/layout` passes against the module's output on a host without a daemon.

💘 Generated with Crush
