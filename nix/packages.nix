# nix/packages.nix
#
# Package lists for the dev shell.
#
{ pkgs }:

let
  versions = import ./versions.nix { inherit pkgs; };
in
rec {
  # Needed to build and test.
  nativeBuildInputs = [
    versions.go
    pkgs.git
    pkgs.cacert
  ];

  # Developer shell only.
  devTools = with pkgs; [
    # Go
    gopls
    gotools
    delve
    go-tools # staticcheck
    versions.golangci-lint
    versions.govulncheck

    # DNS
    versions.knot # knotd, kzonecheck, kdig
    versions.dnsutils # dig

    # Packet inspection (Phase D: verify real ILNP signalling)
    tcpdump
    wireshark-cli

    # Plumbing
    jq
    curl

    # Python (the lab runner and report scripts)
    versions.pythonTypes # python3 with mypy and scapy
    versions.ruff

    # Nix
    versions.nixfmt
    versions.deadnix
    versions.statix
  ];

  # ip(8): the ILNP kernel work is Linux only, and so is iproute2.
  linuxTools = pkgs.lib.optionals pkgs.stdenv.hostPlatform.isLinux [ pkgs.iproute2 ];

  allDevPackages = nativeBuildInputs ++ devTools ++ linuxTools;
}
