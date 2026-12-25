# Local development only. Validate a temporary Linux export and selftest
# before the reviewed patch series is available in this repository.
{
  pkgs,
  linux,
  patch,
  kernel ? null,
}:
let
  build = import ./ilnp.nix;
  binaries = import ../binaries.nix {
    inherit pkgs;
    inherit (pkgs) lib;
    src = import ../lib/goSource.nix {
      inherit (pkgs) lib;
      src = ../..;
    };
    inherit (import ../versions.nix { inherit pkgs; }) goVendorHash;
  };
  candidate =
    if kernel != null then
      kernel
    else
      build {
        inherit pkgs;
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
import ../microvms/handover.nix {
  inherit pkgs;
  kernel = build { inherit pkgs; };
  development = {
    kernel = candidate;
    inherit probe binaries;
  };
}
