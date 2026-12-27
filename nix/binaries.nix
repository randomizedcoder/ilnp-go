# nix/binaries.nix
#
# The buildable cmd/<name>/ entries. Add a name here when a new main
# package lands under cmd/.
#
# Returns { packages, apps }. Another module reads one binary as
# `binaries.packages.<name>`.
{
  lib,
  host,
  mkGoBinary,
  goModules,
}:

let
  # ilnp-probe drives the Linux ILNP socket options: cmd/ilnp-probe has
  # only _linux.go files.
  names = [
    "ilnp-lookup"
    "ilnp-trace"
  ]
  ++ lib.optional host.isLinux "ilnp-probe";
  binaries = lib.genAttrs names (name: mkGoBinary { inherit name; });
in
{
  packages = binaries // {
    default = binaries.ilnp-lookup;
    inherit (goModules) vendoredSource;
  };
  apps = {
    default = binaries.ilnp-lookup;
    inherit (binaries) ilnp-lookup;
  };
}
