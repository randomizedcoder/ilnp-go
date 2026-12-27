#
# flake.nix — ilnp-go
#
# Lists the systems and nothing else. ./nix/default.nix builds every output
# for one system; ./nix/README.md explains the layout and lists the targets.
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
#   nix run path:.#ilnp-vm                               # NixOS on the ILNP kernel (macOS: vfkit; Linux: QEMU)
#
{
  description = "ilnp-go — experimental ILNP (RFC 6740-6744) support for Go";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    # The NixOS guest of `ilnp-vm`, on vfkit (macOS) or QEMU (Linux).
    microvm = {
      url = "github:astro/microvm.nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    { nixpkgs, microvm, ... }:
    let
      inherit (nixpkgs) lib;

      # nix/README.md lists what each system provides: the kernel lab needs
      # x86_64 Linux; PowerDNS and ilnp-probe need Linux.
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];

      # system -> { packages, checks, apps, devShells, formatter }
      perSystem = lib.genAttrs systems (
        system:
        import ./nix {
          pkgs = nixpkgs.legacyPackages.${system};
          src = ./.;
          inherit microvm;
          # What `ilnp-vm` boots: this system, or on macOS the Linux of the
          # same CPU.
          guest = perSystem.${lib.replaceStrings [ "darwin" ] [ "linux" ] system}.scope;
        }
      );
    in
    # Flake outputs are keyed the other way round: packages.<system>.<name>.
    lib.genAttrs [
      "packages"
      "checks"
      "apps"
      "devShells"
      "formatter"
    ] (output: lib.mapAttrs (_: outputs: outputs.${output}) perSystem);
}
