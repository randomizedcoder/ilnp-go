# nix/kernel/development.nix
#
# Local development only. Validate a temporary Linux export and selftest
# before the reviewed patch series is available in this repository.
#
#   linux   a Linux checkout holding the selftest source
#   patch   the candidate series as one patch against the Linux pin
#   kernel  an already built candidate, in place of building `patch`
#
# Not a flake output: nix/README.md ("Development kernel and C probe") has the command.
# Returns a lab runner whose endpoints boot the candidate kernel.
{
  pkgs,
  linux,
  patch,
  kernel ? null,
}:
let
  inherit
    (import ../. {
      inherit pkgs;
      src = ../..;
    })
    scope
    ;
  candidate =
    if kernel != null then
      kernel
    else
      scope.kernel.build {
        patches = [
          {
            name = "development";
            inherit patch;
          }
        ];
        enabled = true;
        kunit = true;
      };
  probe = pkgs.runCommandCC "ilnp-tcp-selftest" { } ''
    mkdir linux
    cp ${linux + "/include/uapi/linux/in6.h"} linux/in6.h
    cc -Wall -Werror -O2 -I. ${linux + "/tools/testing/selftests/net/ilnp_tcp.c"} -o "$out"
  '';
in
scope.lab.mkRunner {
  kernel = scope.kernel.kernels.stock;
  development = {
    kernel = candidate;
    inherit probe;
    binaries = scope.binaries.packages;
  };
}
