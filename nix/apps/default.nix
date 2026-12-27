# nix/apps/default.nix
#
# The helper commands that are run, not just built: each is a package, on
# PATH in the dev shell, and a `nix run path:.#<name>` target.
#
# Returns { packages, apps }.
{
  lib,
  host,
  call,
}:

let
  tools = {
    dns-test-server = call ./dns-test-server.nix { };
    upstream-checkout = call ./upstream-checkout.nix { };
  }
  # nixpkgs marks PowerDNS broken on macOS.
  // lib.optionalAttrs host.isLinux {
    pdns-test-server = call ./pdns-test-server.nix { };
  };
in
{
  packages = tools;
  apps = tools;
}
