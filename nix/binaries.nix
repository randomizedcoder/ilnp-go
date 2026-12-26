# nix/binaries.nix
#
# The buildable cmd/<name>/ entries. Add a name here when a new main
# package lands under cmd/.
#
{
  pkgs,
  lib,
  src,
  goVendorHash,
}:

let
  mkGoBinary = import ./lib/mkGoBinary.nix {
    inherit
      pkgs
      lib
      src
      goVendorHash
      ;
  };
  # ilnp-probe drives the Linux ILNP socket options: cmd/ilnp-probe has
  # only _linux.go files.
  names = [
    "ilnp-lookup"
    "ilnp-trace"
  ]
  ++ lib.optional pkgs.stdenv.hostPlatform.isLinux "ilnp-probe";
in
lib.genAttrs names (name: mkGoBinary { inherit name; })
