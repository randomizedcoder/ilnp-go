# Produce the probe from the same pinned tree and checked series as the guests.
{ pkgs }:
let
  pin = (builtins.fromJSON (builtins.readFile ../../upstream/pins.json)).linux;
  series = import ./series.nix { inherit (pkgs) lib; };
in
pkgs.stdenv.mkDerivation {
  pname = "ilnp-tcp-selftest";
  inherit (pin) version;
  src = pkgs.fetchurl { inherit (pin) url hash; };
  patches = map (item: item.patch) series;
  patchFlags = [
    "-p1"
    "--fuzz=0"
  ];
  postPatch = ''
    sha256sum --check ${../../upstream/patches/linux/files.sha256}
  '';
  dontConfigure = true;
  buildPhase = ''
    mkdir -p headers/linux
    cp include/uapi/linux/in6.h headers/linux/
    cc -Wall -Werror -O2 -Iheaders tools/testing/selftests/net/ilnp_tcp.c -o ilnp_tcp
  '';
  installPhase = "cp ilnp_tcp $out";
}
