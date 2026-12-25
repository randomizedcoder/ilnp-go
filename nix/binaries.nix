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
  names = [
    "ilnp-lookup"
    "ilnp-probe"
    "ilnp-trace"
  ];
in
lib.genAttrs names (name: mkGoBinary { inherit name; })
