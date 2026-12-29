<!--
repo: LarsArtmann/go-nix-helpers
title: "go-standard: a systemd-unit-verify check; the module ships no unit check and every adopter re-finds the sandbox traps"
filed: LarsArtmann/go-nix-helpers#14 (https://github.com/LarsArtmann/go-nix-helpers/issues/14)
-->

> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; I picked it from the candidate list on 2026-12-24 and have not read the body yet. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

**TL;DR**: a Go service built on go-standard that ships a `Type=notify` unit next to its binary has no way to verify that unit through the module. One consumer wrote its own `systemd-analyze verify` check and found three sandbox traps doing it; every adopter meets them again. **Ask: an opt-in unit-file option that adds a `checks.<system>.<package>-systemd-unit-verify` build.**

## What the module has

`7309f0d`: the word `systemd` appears once in the repository's Nix sources, in a comment (`pure-functions.nix:220`). There is no unit option and no check.

## What the consumer wrote

LarsArtmann/go-service-template at `0546c14`, `flake.nix:97-120`: a `runCommand` with `nativeBuildInputs = [ pkgs.systemd ]` that runs `systemd-analyze --user verify` on `systemd/app-user.service`, with the traps in its comments:

- system-scope `verify` mkdirs `/run/systemd` unconditionally and the build sandbox has no `/run`, so the check pins the user unit (the system unit was proven host-side on systemd 262);
- a bare template unit fails verify on the missing executable, so `ExecStart` is rewritten to the flake-built binary;
- offline verify still resolves the unit's dependency targets and the sandbox has no `/usr/lib/systemd/user`, so the systemd package's own user-unit tree is linked under `XDG_CONFIG_HOME`.

None of the three is a fact about the template. Each is a fact about verifying a unit in a Nix build sandbox.

## Fix

- [ ] `systemd.unitFiles = [ ./stargazer-log.service ./stargazer-log-user.service ]` (default `[]`), user and system scope told apart where the file needs it.
- [ ] `checks.<system>.<package>-systemd-unit-verify` runs `systemd-analyze --user verify` on the user units with `ExecStart` rewritten to the built binary and the dependency tree provided.
- [ ] The module README gets one paragraph on the pairing: the unit, `sd_notify` in the binary, and this check.

## To verify

The template's block becomes a one-line option; a planted `ExecStart=/nonexistent` fails the check under `nix flake check`.

💘 Generated with Crush
