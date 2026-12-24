# nix/upstream/default.nix
#
# The upstream patch series, built in the sandbox: x/net at its pin in
# upstream/pins.json with upstream/patches/x-net/*.patch applied, and a
# check that runs the patched package's tests. Keeps the patches applying
# and passing without a network checkout.
{
  pkgs,
  lib,
}:

let
  versions = import ../versions.nix { inherit pkgs; };
  pins = lib.importJSON ../../upstream/pins.json;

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
in
{
  inherit xnetPatched;

  checks.test-upstream-x-net =
    pkgs.runCommand "ilnp-go-test-upstream-x-net"
      {
        nativeBuildInputs = [ versions.go ];
      }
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
}
