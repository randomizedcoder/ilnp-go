# nix/checks/default.nix
#
# Static analysis: formatters, linters and the lab scripts' own unit tests.
# The Go tests are in ../tests.
#
# Returns { checks }; every attribute is a `nix flake check` target.
#
{
  pkgs,
  src,
  versions,
  mkGoCheck,
}:

let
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
  checks = {
    handover-runner = mkRepoCheck "handover-runner" [ pkgs.python3 ] ''
      python3 -B -m unittest discover -s nix/microvms -v
    '';

    # Every Python file is fully annotated in the current syntax (builtin
    # generics, `X | None`, PEP 695 aliases): ruff rejects a missing or dated
    # annotation, mypy checks that the annotations hold. The flags live here
    # so that no tool configuration is shipped with the scripts. The lab
    # scripts run on Linux only, so mypy checks them as Linux code on every
    # host: macOS has no setns, TCP_INFO or AF_PACKET.
    python-types =
      mkRepoCheck "python-types"
        [
          versions.pythonTypes
          versions.ruff
        ]
        ''
          ruff check --no-cache --isolated --target-version py314 \
            --select UP,ANN --ignore ANN401 nix/microvms ilnpv6/testdata
          mypy --strict --no-warn-return-any --implicit-reexport --platform linux \
            --cache-dir /dev/null nix/microvms ilnpv6/testdata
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
  };
}
