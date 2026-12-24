# nix/fuzz-all.nix
#
# Every Go fuzz target, in two forms sharing nix/scripts/fuzz-all.bash:
#
#   script  `fuzz-all` on PATH (dev shell, `nix run path:.#fuzz-all`), run from a
#           checkout so crashers land in testdata/fuzz/.
#   check   the same in the sandbox at a short budget per target.
{
  pkgs,
  mkGoCheck,
  checkFuzztime ? "5s",
}:

let
  versions = import ./versions.nix { inherit pkgs; };
  script = pkgs.writeShellApplication {
    name = "fuzz-all";
    runtimeInputs = [
      versions.go
      pkgs.coreutils
      pkgs.gnugrep
    ];
    text = pkgs.lib.removePrefix "#!/usr/bin/env bash\n" (builtins.readFile ./scripts/fuzz-all.bash);
  };
in
{
  inherit script;
  check = mkGoCheck {
    name = "test-fuzz-smoke";
    script = "FUZZTIME=${checkFuzztime} ${pkgs.lib.getExe script}";
  };
}
