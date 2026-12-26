# Combine existing packages and run only the remaining two T10 labs here.
{
  pkgs,
  handover,
  suites,
  trace,
}:
let
  inherit (import ./matrix.nix { inherit pkgs handover; }) mode;
  replay = pkgs.writeShellApplication {
    name = "ilnp-extended-report";
    runtimeInputs = [
      trace
      pkgs.coreutils
      pkgs.tcpdump
      pkgs.python3
    ];
    text = ''
      exec python3 -B ${./.}/extended_report.py "$@"
    '';
  };
in
pkgs.runCommand "ilnp-extended-kvm" { } ''
  mkdir "$out"
  cd "$out"
  ${pkgs.lib.concatStringsSep "\n" (
    pkgs.lib.mapAttrsToList (
      name: suite: "ln -s ${suite} ${pkgs.lib.removePrefix "test-ilnp-" name}"
    ) suites
  )}
  ln -s contract/plan.md .
  ln -s ${replay}/bin/ilnp-extended-report replay
  cp -r ${mode "go-ilnpnet" "4"} "$out/go-ilnpnet"
  cp -r ${mode "go-ordinary" "4"} "$out/go-ordinary"
  ./replay "$out" > extended.json
''
