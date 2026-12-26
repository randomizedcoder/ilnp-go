# A subset of the actual extended runs, including a two-stream KUnit boot.
{
  pkgs,
  enabled,
  kunitKernel,
  handover,
  lab,
  trace,
}:
let
  normal = import ./matrix.nix { inherit pkgs handover; };
  kunit = import ./matrix.nix {
    inherit pkgs;
    handover = lab;
  };
  replay = pkgs.writeShellApplication {
    name = "ilnp-fast-report";
    runtimeInputs = [
      pkgs.python3
      trace
    ];
    text = ''
      exec python3 -B ${./.}/fast_report.py "$@"
    '';
  };
in
pkgs.runCommand "ilnp-fast" { } ''
  mkdir "$out"
  cd "$out"
  sha256sum ${enabled}/bzImage ${kunitKernel}/bzImage > kernels.sha256
  ${normal.collect "paths" [
    "MOVE-001-c-12"
    "MOVE-001-go-4"
  ]}
  ${normal.collect "recovery" [ "MOVE-008-go-4" ]}
  ${normal.collect "conditions" [ "MOVE-010-go-12" ]}
  ${kunit.collect "shared" [ "MULTI-001-go-12" ]}
  ln -s ${replay}/bin/ilnp-fast-report replay
  ./replay "$out" > fast.json
''
