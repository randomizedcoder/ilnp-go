# nix/microvms/extended.nix
#
# `test-ilnp-extended`: every suite, linked under one directory, plus the
# two T10 Go runs that belong to no suite, and the report over all of it.
{
  pkgs,
  lib,
  normal,
  suites,
  trace,
  reportScripts,
}:
let
  inherit (normal) mode;
  replay = pkgs.writeShellApplication {
    name = "ilnp-extended-report";
    runtimeInputs = [
      trace
      pkgs.coreutils
      pkgs.tcpdump
      pkgs.python3
    ];
    text = ''
      exec python3 -B ${reportScripts}/extended_report.py "$@"
    '';
  };
in
pkgs.runCommand "ilnp-extended-kvm" { } ''
  mkdir "$out"
  cd "$out"
  ${lib.concatStringsSep "\n" (
    lib.mapAttrsToList (name: suite: "ln -s ${suite} ${lib.removePrefix "test-ilnp-" name}") suites
  )}
  ln -s contract/plan.md .
  ln -s ${replay}/bin/ilnp-extended-report replay
  cp -r ${mode "go-ilnpnet" "4"} "$out/go-ilnpnet"
  cp -r ${mode "go-ordinary" "4"} "$out/go-ordinary"
  ./replay "$out" > extended.json
''
