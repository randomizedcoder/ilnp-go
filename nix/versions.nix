# nix/versions.nix
#
# Pinned tool versions. Single source of truth — every other module reads
# from here, so a change propagates to the dev shell, checks and apps. A file
# that needs one names `versions` in its argument list.
#
{ pkgs }:

{
  # Version stamped into the binaries (main.version).
  ilnpVersion = "0.1.0-dev";

  # Go toolchain: the latest release nixpkgs packages. Keep go.mod's `go`
  # line on the same minor version.
  go = pkgs.go_1_27;
  buildGoModule = pkgs.buildGo127Module;

  # Hash of the vendored module graph (nix/lib/goModules.nix). After a
  # go.mod/go.sum change set it to lib.fakeHash, run
  #   nix build path:.#vendoredSource 2>&1 | grep 'got:'
  # and paste the value here.
  goVendorHash = "sha256-kBqalgkq4+/q8HvQbFXND+rYsNFAYgMBgRV2MjteXUM=";

  # Static analysis.
  inherit (pkgs)
    golangci-lint
    govulncheck
    nixfmt
    deadnix
    statix
    ;

  # DNS: knotd serves the fixture zone (RFC 3597 generic records);
  # dig (dnsutils) queries it.
  knot = pkgs.knot-dns;
  inherit (pkgs) dnsutils;

  # Independent packet builder for the ilnpv6 wire fixtures
  # (ilnpv6/testdata/scapy_fixtures.py).
  scapy = pkgs.python3.withPackages (p: [ p.scapy ]);

  # Python type checking (checks.python-types). mypy reads scapy's own
  # annotations to check the fixture builder, so both share one environment.
  pythonTypes = pkgs.python3.withPackages (p: [
    p.mypy
    p.scapy
  ]);
  inherit (pkgs) ruff;
}
