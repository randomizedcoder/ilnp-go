# nix/apps/upstream-checkout.nix
#
# `nix run path:.#upstream-checkout`: go and x/net at upstream/pins.json in
# ./build, with upstream/patches applied. See upstream/README.md.
{ pkgs }:

pkgs.writeShellApplication {
  name = "upstream-checkout";
  runtimeInputs = [
    pkgs.git
    pkgs.jq
    pkgs.coreutils
  ];
  text = pkgs.lib.removePrefix "#!/usr/bin/env bash\n" (
    builtins.readFile ../scripts/upstream-checkout.bash
  );
}
