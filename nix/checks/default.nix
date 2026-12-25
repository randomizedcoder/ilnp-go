# nix/checks/default.nix
#
# Static analysis. Every attribute is a `nix flake check` target.
#
{
  pkgs,
  src,
  mkGoCheck,
}:

let
  versions = import ../versions.nix { inherit pkgs; };

  # A repo-wide check over the full tree (not the Go source subset).
  mkRepoCheck =
    name: inputs: script:
    pkgs.runCommand "ilnp-go-${name}" { nativeBuildInputs = inputs; } ''
      cd ${src}
      ${script}
      touch $out
    '';
in
{
  handover-runner = mkRepoCheck "handover-runner" [ pkgs.python3 ] ''
    python3 -B -m unittest discover -s nix/microvms -v
  '';

  gofmt = mkGoCheck {
    name = "gofmt";
    script = ''
      unformatted=$(gofmt -l $(find . -name '*.go' -not -path './vendor/*'))
      if [ -n "$unformatted" ]; then echo "gofmt: not formatted: $unformatted"; exit 1; fi
    '';
  };

  go-vet = mkGoCheck {
    name = "go-vet";
    script = "go vet ./... && go vet -tags integration ./...";
  };

  golangci-lint = mkGoCheck {
    name = "golangci-lint";
    nativeBuildInputs = [ versions.golangci-lint ];
    script = "golangci-lint run --config .golangci.yml ./...";
  };

  nix-fmt = mkRepoCheck "nix-fmt" [
    versions.nixfmt
    pkgs.findutils
  ] "find . -name '*.nix' -not -path './build/*' -print0 | xargs -0 nixfmt --check";

  deadnix = mkRepoCheck "deadnix" [ versions.deadnix ] "deadnix --fail --exclude ./build .";

  statix = mkRepoCheck "statix" [ versions.statix ] "statix check .";
}
