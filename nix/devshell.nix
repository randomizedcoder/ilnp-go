# nix/devshell.nix
#
# Developer environment. `nix develop` lands here. Helpers are
# writeShellApplication packages, not shellHook functions, so they are
# shellcheck'd and reachable via `nix run` too.
#
{
  pkgs,
  extraPackages ? [ ],
}:

let
  packages = import ./packages.nix { inherit pkgs; };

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
        nixfmt $(git ls-files '*.nix')    Format *.nix

      EOF
    '';
  };
in
pkgs.mkShell {
  name = "ilnp-go-dev";
  packages = packages.allDevPackages ++ extraPackages ++ [ ilnpHelp ];
  shellHook = ''
    ilnp-help
  '';
}
