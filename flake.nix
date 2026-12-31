{
  description = "the <name> service — scaffolded from go-service-template (go-appkit preset spine)";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

    flake-parts = {
      url = "github:hercules-ci/flake-parts";
      inputs.nixpkgs-lib.follows = "nixpkgs";
    };

    # The fleet's Go build standard: packages, devShells, treefmt, templ
    # codegen — see github.com/LarsArtmann/go-nix-helpers.
    go-nix-helpers = {
      url = "github:LarsArtmann/go-nix-helpers";
      inputs.nixpkgs.follows = "nixpkgs";
      # Keep one lock entry per upstream (flake.lock duplicate-pin WARN).
      inputs.flake-parts.follows = "flake-parts";
    };
  };

  outputs =
    inputs@{ self, flake-parts, ... }:
    let
      # The git rev the flake was evaluated at — the image's Version stamp.
      # Hoisted here because flake-parts forbids `self` as a perSystem arg.
      stamp = self.rev or self.dirtyRev or "dev";
      # The one name the Nix outputs carry: packages.<pname>, the
      # packages.<pname>-image package and its apps.<pname>-image-load /
      # -image-push pair, and with them the image repository
      # (container.registry/<pname>). Hoisted so the rename of the README's
      # "Start" section is one edit: every reference below follows.
      pname = "app";
      # The binary's name, taken from its directory under cmd/: it builds
      # bin/<command>, rides as meta.mainProgram into the image entry point
      # (/bin/<command>) and is what `nix run` starts. Independent of pname:
      # a package may ship a differently named binary.
      command = "app";
    in
    flake-parts.lib.mkFlake { inherit inputs; } {
      imports = [ inputs.go-nix-helpers.flakeModules.go-standard ];

      # The docs-command smoke check: every command the living docs name must
      # run clean or carry an explicit skip reason (scripts/docs-command-smoke.sh).
      # In the sandbox we verify the cheap half — script syntax and that the
      # command inventory still matches the living docs; the executable half
      # runs locally and in CI where the network and toolchain exist.
      perSystem =
        {
          pkgs,
          self',
          lib,
          ...
        }:
        let
          # The wordmark's source font (OFL-1.1), outlined by scripts/logo.py
          # so a lockup never needs the webfont. Pinned to upstream tag 2.0.0.
          brandFont =
            (pkgs.fetchFromGitHub {
              owner = "floriankarsten";
              repo = "space-grotesk";
              rev = "7220f5d04813fe83babe76d4fd23e02275021280";
              hash = "sha256-frHmgB3CU+YACIMj0kdeAwrUoVAOZL2xj80fmoHdMao=";
            })
            + "/fonts/ttf/static/SpaceGrotesk-Bold.ttf";
          # scripts/logo.py needs python with fontTools for the outlines and
          # rsvg-convert for the rasters.
          brandToolchain = [
            (pkgs.python3.withPackages (pythonPackages: [ pythonPackages.fonttools ]))
            pkgs.librsvg
          ];
        in
        {
          # Generated templ code has exactly one written form: what BuildFlow's
          # templ-generate step emits (`go tool templ generate`, then
          # goimports, both go.mod tool pins), and CI's drift check diffs the
          # committed files against those two commands. treefmt stays out of
          # it — one normalizer, not two (its goimports merges the same import
          # lines, which kept CI red 2026-11-24 to 26). vendor/* is
          # treefmt-nix's own default exclude; an explicit list replaces it,
          # so it rides along.
          treefmt = {
            programs.gofumpt.excludes = [
              "vendor/*"
              "*_templ.go"
            ];
            programs.goimports.excludes = [
              "vendor/*"
              "*_templ.go"
            ];
          };

          checks =
            let
              docsCommandSmoke =
                pkgs.runCommand "docs-command-smoke"
                  {
                    nativeBuildInputs = [ pkgs.bash ];
                  }
                  ''
                    # A store-path source copied into a directory keeps its
                    # hash-prefixed basename, so each copy names its
                    # destination explicitly.
                    cp ${./README.md} ./README.md
                    cp ${./AGENTS.md} ./AGENTS.md
                    cp ${./CONTRIBUTING.md} ./CONTRIBUTING.md
                    cp ${./FEATURES.md} ./FEATURES.md
                    cp ${./TODO_LIST.md} ./TODO_LIST.md
                    cp ${./ROADMAP.md} ./ROADMAP.md
                    cp ${./CHANGELOG.md} ./CHANGELOG.md
                    mkdir -p docs && cp ${./docs/DOMAIN_LANGUAGE.md} ./docs/DOMAIN_LANGUAGE.md
                    DOCS_DIR=. bash ${./scripts/docs-command-smoke.sh} --self-test || {
                      echo "docs-command smoke self-test failed"
                      exit 1
                    }
                    touch $out
                  '';

              # The systemd units are template artifacts, but their syntax
              # must not rot: verify the system unit against the system
              # manager's rules and the user unit against the user manager's
              # (which refuses DynamicUser= — the reason the variant exists).
              # ExecStart is rewritten to the flake-built binary for the
              # check: the shipped /usr/local/bin and %h/.local/bin targets
              # exist only after an adopter's install, and a bare template
              # fails verify on the missing executable (systemd 262).
              systemdUnitVerify =
                pkgs.runCommand "systemd-unit-verify"
                  {
                    nativeBuildInputs = [ pkgs.systemd ];
                  }
                  ''
                    # systemd-analyze's SYSTEM-scope verify mkdirs /run/systemd
                    # unconditionally (no env or --root override) and the build
                    # sandbox has no /run, so this check pins the USER unit (the
                    # task's gate: `systemd-analyze --user verify` passes); the
                    # system unit's verify was proven host-side on systemd 262.
                    # ExecStart is rewritten to the flake-built binary: the shipped
                    # %h/.local/bin target exists only after an adopter install, and
                    # a bare template unit fails verify on the missing executable.
                    export XDG_RUNTIME_DIR=$TMPDIR
                    # Offline verify still resolves the user unit's dependency
                    # targets (basic.target/default.target); the sandbox has
                    # no /usr/lib/systemd/user, so the systemd package's own
                    # user-unit tree supplies them.
                    export XDG_CONFIG_HOME=$TMPDIR/config
                    mkdir -p $XDG_CONFIG_HOME/systemd
                    ln -s ${pkgs.systemd}/example/systemd/user $XDG_CONFIG_HOME/systemd/user
                    sed "s|^ExecStart=.*|ExecStart=${self'.packages.${pname}}/bin/${command}|" ${./systemd/app-user.service} > user.service
                    systemd-analyze --user verify ./user.service
                    touch $out
                  '';

              # The library audit series under docs/review/libs/ is a set of
              # snapshots nobody rewrites, so its internal consistency needs a
              # mechanical gate: report count, provenance headers, every score
              # re-derived from its own inventory table, the dashboard's
              # ranking, and the verify-block lint (scripts/audit-series.py).
              auditSeries =
                pkgs.runCommand "audit-series"
                  {
                    nativeBuildInputs = [ pkgs.python3 ];
                  }
                  ''
                    cp -r ${./docs/review/libs} ./libs
                    mkdir -p docs/review scripts
                    ln -s ../../libs docs/review/libs
                    cp ${./scripts/audit-series.py} scripts/audit-series.py
                    python3 scripts/audit-series.py || {
                      echo "audit-series gate failed"
                      exit 1
                    }
                    touch $out
                  '';

              # Every `nix build` in a workflow re-points a workspace link, so a
              # step that reads a link two earlier builds produced gets the
              # wrong output (CI run 47264562905: `archive not found:
              # result/layout`). The guard fails on that shape, and proves
              # itself on the regression before it reads the real workflows
              # (scripts/ci-nix-out-links.py).
              ciNixOutLinks =
                pkgs.runCommand "ci-nix-out-links"
                  {
                    nativeBuildInputs = [ (pkgs.python3.withPackages (ps: [ ps.pyyaml ])) ];
                  }
                  ''
                    cp -r ${./.github} .github
                    mkdir -p scripts
                    cp ${./scripts/ci-nix-out-links.py} scripts/ci-nix-out-links.py
                    python3 scripts/ci-nix-out-links.py --self-test || {
                      echo "ci-nix-out-links self-test failed"
                      exit 1
                    }
                    python3 scripts/ci-nix-out-links.py || {
                      echo "ci-nix-out-links gate failed"
                      exit 1
                    }
                    touch $out
                  '';

              # The committed brand files are the generator's output, so this
              # check regenerates them next to a store copy and fails on any
              # byte that differs: a hand edit, a renamed service, or a
              # geometry change without `nix run .#logo`. The name comes from
              # the Go constant the generator reads in the app.
              logoDrift =
                pkgs.runCommand "logo-drift"
                  {
                    nativeBuildInputs = brandToolchain;
                    committed = ./internal/brand/assets;
                  }
                  ''
                    cp -r "$committed" assets
                    python3 ${./scripts/logo.py} --check --out "$PWD/assets" --font ${brandFont} \
                      --name-source ${./internal/app/service.go}
                    touch $out
                  '';

              # The CI lint job installs golangci-lint by hand (the v2 binary
              # does not run under golangci-lint-action), so its pin can drift
              # from the binary every `nix develop` shell carries. CI's lint
              # run is the gating one and the local step reports warnings, so
              # a skew means the two never lint with the same binary
              # (stargazer-log's first CI run linted on v2.15.0 while the
              # fleet was on v2.16.0, 2026-12-30). The check reads the pin
              # back from the workflow and fails unless it is the locked
              # nixpkgs version.
              ciLintPin =
                pkgs.runCommand "ci-lint-pin"
                  {
                    workflow = ./.github/workflows/ci.yml;
                    expected = pkgs.golangci-lint.version;
                  }
                  ''
                    grep -qF "golangci-lint@v$expected" "$workflow" || {
                      echo "ci.yml must install golangci-lint v$expected, the devShell's binary (found another pin)"
                      exit 1
                    }
                    grep -qF "key: golangci-lint-v$expected" "$workflow" || {
                      echo "ci.yml's golangci-lint cache key must name v$expected"
                      exit 1
                    }
                    touch $out
                  '';
            in
            lib.mkMerge [
              { docs-command-smoke = docsCommandSmoke; }
              { logo-drift = logoDrift; }
              { audit-series = auditSeries; }
              { ci-nix-out-links = ciNixOutLinks; }
              { ci-lint-pin = ciLintPin; }
              (lib.optionalAttrs pkgs.stdenv.hostPlatform.isLinux {
                systemd-unit-verify = systemdUnitVerify;
                # The daemonless half of the image smoke: turn the nix2container
                # spec into an OCI layout that scripts/image-smoke.sh loads
                # (as is under podman, converted to a docker archive under
                # docker). Booting needs a daemon, so it happens in CI and
                # locally. Linux-only like the image itself.
                image-smoke-archive =
                  pkgs.runCommand "image-smoke-archive"
                    {
                      nativeBuildInputs = [ pkgs.jq ];
                    }
                    ''
                      # The fleet module's copy app carries the skopeo built with the
                      # `nix:` transport; a stock skopeo rejects that transport.
                      # Parse it out of the app's PATH export so this check rides
                      # whatever skopeo the module chose — and fails loudly the day
                      # the module stops providing one.
                      skopeo_nix=$(sed -n 's#^export PATH=".*\(/nix/store/[^/]*-skopeo-[0-9.]*\)/bin.*$#\1/bin/skopeo#p' ${
                        self'.apps."${pname}-image-load".program
                      } | head -1)
                      test -n "$skopeo_nix" || { echo "no nix-transport skopeo found in app-image-load"; exit 1; }
                      mkdir -p $out/tmp
                      export HOME=$out/tmp
                      # containers/image stages copy temporaries under /var/tmp by
                      # default (CONTAINERS_IMAGE_TMP), which is not writable in the
                      # build sandbox — point the copy at $out. This is why the
                      # destination is a layout and not a docker archive: skopeo's
                      # docker-archive destination hard-codes /var/tmp for its temp
                      # layer and ignores CONTAINERS_IMAGE_TMP.
                      export CONTAINERS_IMAGE_TMP=$out/tmp
                      "$skopeo_nix" --insecure-policy copy nix:${
                        self'.packages."${pname}-image"
                      } oci:$out/layout:${pname}:latest
                      test -s $out/layout/index.json
                      manifest_digest=$(jq -r '.manifests[0].digest' $out/layout/index.json)
                      manifest=$out/layout/blobs/sha256/''${manifest_digest#sha256:}
                      test -s "$manifest"
                      config_digest=$(jq -r '.config.digest' "$manifest")
                      config=$out/layout/blobs/sha256/''${config_digest#sha256:}
                      test -s "$config"
                      jq -e --arg stamp '${stamp}' '
                        .architecture == "amd64"
                        and .config.Entrypoint == ["/bin/${command}"]
                        and .config.Cmd == ["serve"]
                        and .config.User == "65532:65532"
                        and (.config.Env | index("SSL_CERT_FILE=/etc/ssl/certs/ca-bundle.crt") != null)
                        and (.config.ExposedPorts | has("8080/tcp"))
                        and .config.Labels["org.opencontainers.image.version"] == $stamp
                      ' "$config" || { echo "posture or stamp assertion failed"; exit 1; }
                      layers=$(jq '.layers | length' "$manifest")
                      diffs=$(jq '.rootfs.diff_ids | length' "$config")
                      test "$layers" -eq "$diffs" || { echo "layer/diff_id count mismatch: $layers vs $diffs"; exit 1; }
                    '';
              })
            ];

          # `nix run .#logo` rewrites the committed brand files from the one
          # geometry definition in scripts/logo.py; `-- --check` compares.
          apps.logo = {
            type = "app";
            program = lib.getExe (
              pkgs.writeShellApplication {
                name = "logo";
                runtimeInputs = brandToolchain ++ [ pkgs.git ];
                text = ''
                  root="$(git rev-parse --show-toplevel 2>/dev/null || pwd)"
                  python3 ${./scripts/logo.py} --out "$root/internal/brand/assets" --font ${brandFont} --name-source "$root/internal/app/service.go" "$@"
                '';
              }
            );
            meta.description = "Regenerate the brand files from scripts/logo.py (--check compares)";
          };
        };

      go-standard = {
        inherit pname;
        description = "the <name> service";
        # The module names the main program after pname unless told otherwise;
        # the command directory is the truth here (README "Start", step 5).
        extraMeta.mainProgram = command;
        goPkgAttr = "go_1_27";
        # go-standard builds the exact go.mod floor from the go.dev source
        # tarball, so the toolchain is this repo's pin, not nixpkgs' schedule
        # (nixpkgs' go_1_27 was 1.27.3 when this outrun was added and lagged
        # the floor at every earlier patch). GOTOOLCHAIN is local in the
        # sandbox, so the auto-download is no option either. Bump the version
        # here AND the hash in goTarballHash.nix on every floor train (a
        # stale hash fails the fetch loudly).
        goTarballVersion = "1.27.5";
        goTarballHash = import ./goTarballHash.nix;
        # Filled by the first `nix build` (it prints the real hash); see
        # vendorHash.nix.
        vendorHash = import ./vendorHash.nix;
        subPackages = [ "./cmd/${command}" ];

        # The brand files outside the binary: a deployment that shows the
        # mark elsewhere (a dashboard tile, a docs page) reads
        # <package>.brandAssets/<file>.svg, which rides the same rev as the
        # binary it belongs to.
        extraBuildAttrs = pkgs: {
          passthru.brandAssets = pkgs.lib.fileset.toSource {
            root = ./internal/brand/assets;
            fileset = pkgs.lib.fileset.unions [
              ./internal/brand/assets/mark.svg
              ./internal/brand/assets/logo.svg
              ./internal/brand/assets/logo-light.svg
            ];
          };
        };

        # Stamp internal/app.Version (read by /version + appkit_build_info)
        # with the git revision — the old Dockerfile -X flag, now here.
        ldflags = [
          "-s"
          "-w"
          "-X github.com/example/go-service-template/internal/app.Version=${
            self.rev or self.dirtyRev or "dev"
          }"
        ];

        # OCI image built from Nix (nix2container, auto-wired by the
        # composite module — no extra flake input): non-root 65532:65532,
        # cacert included, content-hash tag. Linux-only outputs:
        # packages.app-image, apps.app-image-load / app-image-push,
        # checks.<system>.container-structure.
        container = {
          enable = true;
          cmd = [ "serve" ];
          exposedPorts = [ "8080/tcp" ];
        };
      };
    };
}
