# nix/apps/dns-test-server.nix
#
# `nix run path:.#dns-test-server`: knotd serving testdata/zones/ilnp.test.zone
# in the foreground. Run from the repo root so edits to the zone apply on
# restart. LISTEN overrides the address (knot syntax, ADDR@PORT).
{ pkgs }:

let
  versions = import ../versions.nix { inherit pkgs; };
in
pkgs.writeShellApplication {
  name = "dns-test-server";
  runtimeInputs = [
    versions.knot
    pkgs.coreutils
    pkgs.gnused
  ];
  text = ''
    zone=$PWD/testdata/zones/ilnp.test.zone
    if [[ ! -f $zone ]]; then
      echo "dns-test-server: run from the ilnp-go repo root" >&2
      exit 2
    fi
    listen=''${LISTEN:-127.0.0.1@5353}
    kzonecheck -o ilnp.test. "$zone"
    rundir=$(mktemp -d)
    trap 'rm -rf "$rundir"' EXIT
    sed -e "s|@ZONEFILE@|$zone|" -e "s|@RUNDIR@|$rundir|g" -e "s|@LISTEN@|$listen|" \
      ${../scripts/knot.conf.in} > "$rundir/knot.conf"
    echo "dns-test-server: ilnp.test. on $listen (Ctrl-C to stop)"
    knotd -c "$rundir/knot.conf"
  '';
}
