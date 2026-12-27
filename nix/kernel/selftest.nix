# nix/kernel/selftest.nix
#
# The C probe the guests run (tools/testing/selftests/net/ilnp_tcp.c), built
# from the same pinned tree and checked series as the guest kernels.
#
# Returns the probe binary as a single-file derivation.
{
  pkgs,
  pins,
  fetchPin,
  patchSeries,
}:

pkgs.stdenv.mkDerivation {
  pname = "ilnp-tcp-selftest";
  inherit (pins.linux) version;
  src = fetchPin "linux";
  patches = map (item: item.patch) patchSeries;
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
