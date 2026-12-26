#
# flake.nix — ilnp-go
#
# Thin orchestrator. Every concern lives under ./nix/ and is wired up here;
# see ./nix/default.nix for the per-system aggregator and ./nix/README.md for
# the target index.
#
#   nix develop path:.                                   # dev shell (ilnp-help lists commands)
#   nix flake check path:. -L                            # lint, unit, race, fuzz smoke, DNS zone
#   nix build path:.#checks.<system>.test-dns-zone -L
#                                                        # knotd in the sandbox + integration test
#   nix build path:.                                     # ilnp-lookup (the default package)
#   nix run path:.#dns-test-server                       # knotd serving ilnp.test. on 127.0.0.1:5353
#   nix run path:. -- -server 127.0.0.1:5353 mobile.ilnp.test
#                                                        # ilnp-lookup against it
#   nix run path:.#fuzz-all                              # every Fuzz* target (FUZZTIME=30s each)
#   nix run path:.#upstream-checkout                     # go + x/net at upstream/pins.json in ./build
#
{
  description = "ilnp-go — experimental ILNP (RFC 6740-6744) support for Go";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    {
      nixpkgs,
      flake-utils,
      ...
    }:
    let
      # nix/README.md lists what each system provides: the kernel lab needs
      # x86_64 Linux; PowerDNS and ilnp-probe need Linux.
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];
    in
    flake-utils.lib.eachSystem systems (
      system:
      let
        pkgs = import nixpkgs { inherit system; };
        aggregator = import ./nix {
          inherit pkgs;
          inherit (nixpkgs) lib;
          src = ./.;
        };
      in
      {
        inherit (aggregator)
          packages
          devShells
          checks
          apps
          formatter
          ;
      }
    );
}
