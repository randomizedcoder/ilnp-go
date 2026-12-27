# nix/devshell.nix
#
# Developer environment. `nix develop` lands here. Helpers are
# writeShellApplication packages, not shellHook functions, so they are
# shellcheck'd and reachable via `nix run` too.
#
# Returns the shell. Add a tool to `devTools`; pin it in versions.nix first
# when a check uses it too.
#
{
  pkgs,
  lib,
  host,
  versions,
  binaries,
  fuzzAll,
  tools,
}:

let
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
  linuxTools = lib.optionals host.isLinux [ pkgs.iproute2 ];

  # This repository's own commands.
  ownTools = [
    binaries.packages.ilnp-lookup
    fuzzAll.script
    tools.packages.dns-test-server
    tools.packages.upstream-checkout
  ];

  ilnpHelp = pkgs.writeShellApplication {
    name = "ilnp-help";
    runtimeInputs = [ pkgs.coreutils ];
    text = ''
      cat <<'EOF'

      ilnp-go dev shell
      =================
      Go:
        go test ./...                     Unit tests
        go test -race ./...               Race detector
        golangci-lint run                 Lint (.golangci.yml)
        gofmt -l $(git ls-files '*.go')   Format check (skips ./build)
        fuzz-all                          Every Fuzz* target (FUZZTIME=30s,
                                          FUZZ_FILTER=<regex>)

      DNS fixture (testdata/zones/ilnp.test.zone):
        dns-test-server                   knotd on 127.0.0.1:5353 (LISTEN=addr@port)
        dig @127.0.0.1 -p 5353 node.ilnp.test. TYPE104
        ilnp-lookup -server 127.0.0.1:5353 mobile.ilnp.test
        ILNP_DNS_ADDR=127.0.0.1:5353 go test -tags integration ./...

      Upstream (go + x/net forks, see upstream/README.md):
        upstream-checkout                 Clone at upstream/pins.json into ./build
                                          (own go.mod: ./... stops there)

      Nix:
        nix flake check path:. -L         Every check
        nix build path:.#ilnp-go-linux-riscv64
                                          Cross-built binaries (also
                                          linux-arm64, linux-s390x, darwin-arm64)
        nix run path:.#ilnp-vm            NixOS on the ILNP kernel in one VM
                                          (macOS: vfkit; Linux: QEMU)
        nixfmt $(git ls-files '*.nix')    Format *.nix

      EOF
    '';
  };
in
pkgs.mkShell {
  name = "ilnp-go-dev";
  packages = nativeBuildInputs ++ devTools ++ linuxTools ++ ownTools ++ [ ilnpHelp ];
  shellHook = ''
    ilnp-help
  '';
}
