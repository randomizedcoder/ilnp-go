# nix/fuzz-all.nix
#
# Every Go fuzz target, in two forms sharing nix/scripts/fuzz-all.bash:
#
#   script  `fuzz-all` on PATH (dev shell, `nix run path:.#fuzz-all`), run from a
#           checkout so crashers land in testdata/fuzz/.
#   check   the same in the sandbox at a short budget per target.
#
# Returns { script, packages, apps, checks }.
{
  pkgs,
  lib,
  versions,
  mkGoCheck,
  checkFuzztime ? "5s",
}:

let
  script = pkgs.writeShellApplication {
    name = "fuzz-all";
    runtimeInputs = [
      versions.go
      pkgs.coreutils
      pkgs.gnugrep
    ];
    text = lib.removePrefix "#!/usr/bin/env bash\n" (builtins.readFile ./scripts/fuzz-all.bash);
  };
in
{
  inherit script;
  packages.fuzz-all = script;
  apps.fuzz-all = script;
  checks.test-fuzz-smoke = mkGoCheck {
    name = "test-fuzz-smoke";
    script = "FUZZTIME=${checkFuzztime} ${lib.getExe script}";
  };
}
