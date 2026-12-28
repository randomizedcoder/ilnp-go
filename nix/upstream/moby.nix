# nix/upstream/moby.nix
#
# The Docker daemon (moby) with upstream/patches/moby: NID and L64 records
# (RFC 6742) in the embedded DNS server, for the containers of a network
# that has the com.docker.network.ilnp option.
#
#   mobyPatched  the nixpkgs docker_29 daemon recipe with its source
#                replaced by the pin in upstream/pins.json, and the series
#                applied. The pin is a commit of the fork's master, which
#                is ahead of the release that nixpkgs builds: the version
#                keeps the release number, for the NixOS Docker module,
#                and names the commit.
#   check        the series applies to the pin with no fuzz and no
#                offset, and the tests that need no root pass, under
#                the race detector: the option's values, the values
#                derived from an address, and the resolver's replies
#                and their order.
#
# The tests that need a network namespace or a daemon run in moby's own
# development container: docs/docker-ilnp-dns-implementation-status.md.
#
# Returns { mobyPatched, check }.
{
  pkgs,
  lib,
  mkLoggedCheck,
  patchesIn,
  pins,
  versions,
}:

let
  pin = pins.moby;
  shortRev = lib.substring 0 12 pin.rev;
  series = patchesIn ../../upstream/patches/moby;
  # The tests of the series that need no root.
  tests = [
    "TestILNPOptionValues"
    "TestILNPRecords"
    "TestILNPReplies"
    "TestILNPReplyOrder"
  ];

  src = pkgs.fetchgit {
    inherit (pin) url rev hash;
  };

  mobyPatched = pkgs.docker_29.moby.overrideAttrs (
    old:
    let
      version = "${old.version}-ilnp-${shortRev}";
    in
    {
      pname = "moby-ilnp";
      inherit version src;
      patches = (old.patches or [ ]) ++ series;
      # As the check below applies them: a hunk that only fits with fuzz
      # is a source nobody reviewed.
      patchFlags = [
        "-p1"
        "--fuzz=0"
      ];

      # The nixpkgs recipe has its own version and commit written into
      # this phase, so an override of `version` alone would not reach the
      # binary.
      buildPhase = ''
        runHook preBuild

        export GOCACHE="$TMPDIR/go-cache"
        export AUTO_GOPATH=1
        export DOCKER_GITCOMMIT="${shortRev}"
        export VERSION="${version}"
        ./hack/make.sh dynbinary

        runHook postBuild
      '';
    }
  );
in
{
  inherit mobyPatched;

  check = mkLoggedCheck {
    name = "test-upstream-moby";
    cc = true;
    nativeBuildInputs = [ versions.go ];
    # The source vendors its dependencies: no modules are fetched.
    setup = ''
      cp -r ${src} ./moby && chmod -R +w ./moby
      cd ./moby
      export HOME=$(mktemp -d)
      export GOCACHE=$HOME/go-cache GOMODCACHE=$HOME/mod
      export GOPROXY=off GOFLAGS=-mod=vendor GOTOOLCHAIN=local
    '';
    script = ''
      for p in ${lib.concatMapStringsSep " " (p: "${p}") series}; do
        echo "=== ''${p#*-}"
        patch -p1 --fuzz=0 --no-backup-if-mismatch < $p | tee $HOME/patch.out
        if grep -Eq 'offset|fuzz' $HOME/patch.out; then
          echo "the patch does not apply exactly"
          exit 1
        fi
      done
      pkg=./daemon/libnetwork
      unformatted=$(gofmt -l daemon/libnetwork/*ilnp*.go integration/networking/ilnp_linux_test.go)
      [ -z "$unformatted" ] || { echo "gofmt: $unformatted"; exit 1; }
      go vet $pkg ./integration/networking
      go test -race -count=1 -v -run '^(${lib.concatStringsSep "|" tests})$' $pkg | tee $HOME/test.out
      # A test that is renamed away is not run, and `go test` still ends
      # with 0.
      for t in ${toString tests}; do
        if ! grep -q "^--- PASS: $t " $HOME/test.out; then
          echo "$t did not run"
          exit 1
        fi
      done
    '';
  };
}
