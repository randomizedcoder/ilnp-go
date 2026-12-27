# nix/cross.nix
#
# Cross-compiled binaries and checks, generated from ./cross-targets.nix. Go
# cross-compiles with the host toolchain (GOOS/GOARCH, cgo off), so every
# host builds every target and no cross C compiler is involved.
#
#   packages.ilnp-go-<target>      every cmd/ binary the target has
#   checks.cross-vet-<target>      vet, and every test binary links
#   checks.test-go-unit-<target>   the unit tests under qemu-user (Linux
#                                  hosts, targets with an emulator)
#
# Returns { packages, checks }.
#
{
  pkgs,
  lib,
  host,
  versions,
  mkGoCheck,
  goModules,
}:

let
  inherit (goModules) vendoredSource;
  targets = import ./cross-targets.nix;
  emulated = lib.filterAttrs (_: target: target.emulator != null) targets;

  forTargets =
    set: prefix: build:
    lib.mapAttrs' (name: target: lib.nameValuePair "${prefix}-${name}" (build name target)) set;

  crossEnv = target: "export GOOS=${target.goos} GOARCH=${target.goarch}";

  # `./cmd/...` leaves out a command with no files for the target
  # (ilnp-probe off Linux).
  package =
    name: target:
    pkgs.runCommand "ilnp-go-${name}-${versions.ilnpVersion}"
      {
        nativeBuildInputs = [ versions.go ];
        meta.description = "ilnp-go binaries for ${target.goos}/${target.goarch}";
      }
      ''
        cd ${vendoredSource}
        export HOME=$(mktemp -d)
        export GOCACHE=$HOME/go-cache GOFLAGS=-mod=vendor GOTOOLCHAIN=local CGO_ENABLED=0
        ${crossEnv target}
        mkdir -p $out/bin
        go build -trimpath -buildvcs=false \
          -ldflags "-s -w -X main.version=${versions.ilnpVersion}" \
          -o $out/bin/ ./cmd/...
      '';

  vet =
    name: target:
    mkGoCheck {
      name = "cross-vet-${name}";
      script = ''
        ${crossEnv target}
        go vet ./...
        go vet -tags integration ./...
        go test -c -o "$(mktemp -d)/" ./...
      '';
    };

  # The test binaries are static (cgo off), so qemu-user runs them without
  # a target sysroot. `file` records in the log that they are the target's,
  # not the host's.
  unit =
    name: target:
    mkGoCheck {
      name = "test-go-unit-${name}";
      nativeBuildInputs = [
        pkgs.qemu-user
        pkgs.file
      ];
      script = ''
        ${crossEnv target}
        probe=$(mktemp -d)
        go test -c -o "$probe/" ./ilnpv6
        file -b "$probe/ilnpv6.test"
        go test -count=1 -v -exec ${target.emulator} ./...
      '';
    };
in
{
  packages = forTargets targets "ilnp-go" package;
  checks =
    forTargets targets "cross-vet" vet
    // lib.optionalAttrs host.isLinux (forTargets emulated "test-go-unit" unit);
}
