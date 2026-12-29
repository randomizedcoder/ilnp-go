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
#   moby   the Docker daemon at its pin in upstream/pins.json with
#          upstream/patches/moby applied; see ./moby.nix. Linux only.
#
# Returns { packages, checks }, and pdnsPatched and pdnsNamedConf for
# ../apps/pdns-test-server.nix.
{
  pkgs,
  lib,
  host,
  versions,
  pins,
  call,
  mkGoCheck,
  mkLoggedCheck,
}:

let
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
  pdns = call ./pdns.nix { inherit patchesIn; };
  moby = call ./moby.nix { inherit patchesIn; };
in
{
  inherit (pdns) pdnsPatched;
  pdnsNamedConf = pdns.namedConf;

  packages = {
    x-net-patched = xnetPatched;
    go-patched = goPatched;
  }
  // lib.optionalAttrs host.isLinux {
    pdns-patched = pdns.pdnsPatched;
    moby-patched = moby.mobyPatched;
  };

  # vendor/ holds x/net at the same pin (go.mod), so the patched package
  # files replace the vendored ones one for one.
  checks =
    lib.optionalAttrs host.isLinux {
      test-pdns-ilnp = pdns.check;
      test-upstream-moby = moby.check;
    }
    // {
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

      test-upstream-x-net = mkLoggedCheck {
        name = "test-upstream-x-net";
        nativeBuildInputs = [ versions.go ];
        # dns/dnsmessage imports only the standard library: no modules are
        # fetched.
        setup = ''
          cp -r ${xnetPatched} ./net && chmod -R +w ./net
          cd ./net
          export HOME=$(mktemp -d)
          export GOCACHE=$HOME/go-cache GOMODCACHE=$HOME/mod
          export GOPROXY=off GOFLAGS=-mod=mod GOTOOLCHAIN=local CGO_ENABLED=0
        '';
        script = ''
          pkg=./dns/dnsmessage
          unformatted=$(gofmt -l dns/dnsmessage)
          [ -z "$unformatted" ] || { echo "gofmt: $unformatted"; exit 1; }
          go vet $pkg
          go test -count=1 -v $pkg
          go test -count=1 -run '^$' -fuzz '^FuzzILNPUnpackPack$' -fuzztime 5s $pkg
          go test -count=1 -run '^$' -fuzz '^FuzzUnpackPack$' -fuzztime 5s $pkg
        '';
      };

      # The patched toolchain's own tests. Its GOROOT is read-only in the store;
      # go test needs only a writable GOCACHE. cc: -race needs cgo.
      test-upstream-go = mkLoggedCheck {
        name = "test-upstream-go";
        cc = true;
        nativeBuildInputs = [ goPatched ];
        setup = ''
          export HOME=$(mktemp -d)
          export GOCACHE=$HOME/go-cache GOTOOLCHAIN=local GOFLAGS=
        '';
        script = ''
          goroot=$(go env GOROOT)
          go version
          unformatted=$(gofmt -l $goroot/src/net/dnsclient_ilnp_test.go \
            $goroot/src/vendor/golang.org/x/net/dns/dnsmessage)
          [ -z "$unformatted" ] || { echo "gofmt: $unformatted"; exit 1; }
          go vet net
          go test -count=1 -v -run ILNP net
          # The sandbox has no /etc/services, which the libc port lookups
          # of these two tests read.
          go test -short -count=1 -skip '^TestCgoLookupPort' net go/build
          go test -race -count=1 -run 'ILNP|DNS' net
        '';
      };
    };
}
