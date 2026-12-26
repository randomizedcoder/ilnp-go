# nix/upstream/default.nix
#
# The upstream patch series, built in the sandbox, so the patches keep
# applying and passing without a network checkout:
#
#   x/net  at its pin in upstream/pins.json with upstream/patches/x-net
#          applied; checks.test-upstream-x-net runs dns/dnsmessage tests.
#   go     the nixpkgs toolchain with upstream/patches/go appended to its
#          own patches (the pin must be the same release, asserted below);
#          checks.test-upstream-go runs the net tests with it.
#   ilnp-go this module's tests with the patched dnsmessage swapped into
#          its vendor tree (checks.test-go-xnet-patched): the module must
#          work with either codec.
#   pdns   the nixpkgs PowerDNS Authoritative Server with
#          upstream/patches/pdns applied; see ./pdns.nix. Linux only:
#          nixpkgs marks PowerDNS broken on macOS.
{
  pkgs,
  lib,
  mkGoCheck,
}:

let
  versions = import ../versions.nix { inherit pkgs; };
  pins = lib.importJSON ../../upstream/pins.json;
  inherit (pkgs.stdenv.hostPlatform) isDarwin isLinux;
  # The Go net tests listen on loopback, which the macOS sandbox blocks
  # unless a derivation asks for it.
  loopback = lib.optionalAttrs isDarwin { __darwinAllowLocalNetworking = true; };

  patchesIn =
    dir:
    map (n: dir + "/${n}") (
      lib.sort lib.lessThan (lib.filter (lib.hasSuffix ".patch") (lib.attrNames (builtins.readDir dir)))
    );

  xnetPatched = pkgs.applyPatches {
    name = "x-net-ilnp";
    src = pkgs.fetchgit {
      inherit (pins."x-net") url rev hash;
    };
    patches = patchesIn ../../upstream/patches/x-net;
  };
  # nixpkgs builds Go from the release tarball; the Go series is written
  # against the git tag of the same release, which has the same tree.
  goPatched =
    assert lib.assertMsg (
      pins.go.ref == "go${versions.go.version}"
    ) "upstream/pins.json go ref ${pins.go.ref} differs from the nixpkgs Go, go${versions.go.version}";
    versions.go.overrideAttrs (old: {
      pname = "go-ilnp";
      patches = (old.patches or [ ]) ++ patchesIn ../../upstream/patches/go;
    });
  pdns = import ./pdns.nix {
    inherit
      pkgs
      lib
      mkGoCheck
      patchesIn
      pins
      ;
  };
in
{
  inherit xnetPatched goPatched;
  inherit (pdns) pdnsPatched;
  pdnsNamedConf = pdns.namedConf;

  # vendor/ holds x/net at the same pin (go.mod), so the patched package
  # files replace the vendored ones one for one.
  checks = lib.optionalAttrs isLinux { test-pdns-ilnp = pdns.check; } // {
    test-go-xnet-patched = mkGoCheck {
      name = "test-go-xnet-patched";
      script = ''
        dst=vendor/golang.org/x/net/dns/dnsmessage
        grep -qx '# golang.org/x/net ${pins."x-net".ref}' vendor/modules.txt
        chmod -R +w $dst
        rm $dst/*.go
        for f in ${xnetPatched}/dns/dnsmessage/*.go; do
          case $f in *_test.go) ;; *) cp $f $dst/ ;; esac
        done
        grep -q 'TypeNID' $dst/ilnp.go
        go vet ./...
        go test -count=1 ./...
      '';
    };

    test-upstream-x-net =
      pkgs.runCommand "ilnp-go-test-upstream-x-net"
        (
          {
            nativeBuildInputs = [ versions.go ];
          }
          // loopback
        )
        ''
          cp -r ${xnetPatched} ./net && chmod -R +w ./net
          cd ./net
          export HOME=$(mktemp -d)
          export GOCACHE=$HOME/go-cache GOMODCACHE=$HOME/mod
          # dns/dnsmessage imports only the standard library: no modules
          # are fetched.
          export GOPROXY=off GOFLAGS=-mod=mod GOTOOLCHAIN=local CGO_ENABLED=0
          pkg=./dns/dnsmessage
          # Each step ends in `|| exit 1`: errexit is ignored inside `if !`.
          if ! (
            unformatted=$(gofmt -l dns/dnsmessage) || exit 1
            [ -z "$unformatted" ] || { echo "gofmt: $unformatted"; exit 1; }
            go vet $pkg || exit 1
            go test -count=1 -v $pkg || exit 1
            go test -count=1 -run '^$' -fuzz '^FuzzILNPUnpackPack$' -fuzztime 5s $pkg || exit 1
            go test -count=1 -run '^$' -fuzz '^FuzzUnpackPack$' -fuzztime 5s $pkg || exit 1
          ) > $HOME/log 2>&1; then
            cat $HOME/log
            exit 1
          fi
          cp $HOME/log $out
        '';

    # The patched toolchain's own tests. Its GOROOT is read-only in the store;
    # go test needs only a writable GOCACHE. runCommandCC: -race needs cgo.
    test-upstream-go =
      pkgs.runCommandCC "ilnp-go-test-upstream-go"
        (
          {
            nativeBuildInputs = [ goPatched ];
          }
          // loopback
        )
        ''
          export HOME=$(mktemp -d)
          export GOCACHE=$HOME/go-cache GOTOOLCHAIN=local GOFLAGS=
          goroot=$(go env GOROOT)
          # Each step ends in `|| exit 1`: errexit is ignored inside `if !`.
          if ! (
            go version || exit 1
            unformatted=$(gofmt -l $goroot/src/net/dnsclient_ilnp_test.go \
              $goroot/src/vendor/golang.org/x/net/dns/dnsmessage) || exit 1
            [ -z "$unformatted" ] || { echo "gofmt: $unformatted"; exit 1; }
            go vet net || exit 1
            go test -count=1 -v -run ILNP net || exit 1
            # The sandbox has no /etc/services, which the libc port lookups
            # of these two tests read.
            go test -short -count=1 -skip '^TestCgoLookupPort' net go/build || exit 1
            go test -race -count=1 -run 'ILNP|DNS' net || exit 1
          ) > $HOME/log 2>&1; then
            cat $HOME/log
            exit 1
          fi
          cp $HOME/log $out
        '';
  };
}
