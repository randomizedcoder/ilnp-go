# nix/lib/mkLoggedCheck.nix
#
# One sandboxed check that keeps its output. Returns a builder:
#
#   mkLoggedCheck { name, setup, script, nativeBuildInputs ? [ ], cc ? false }
#
#   setup   runs first, in the builder's shell: unpack the sources, export
#           the environment. It must export a writable HOME, where the log
#           is kept.
#   script  the check. It runs in its own bash with errexit and pipefail, so
#           any failing command fails the check (errexit would be ignored
#           inside `if ! ( ... )`).
#   cc      add a C compiler (runCommandCC), which `go test -race` needs.
#
# The script's output (stdout and stderr) becomes $out; on failure it is
# printed and the build fails. On macOS the sandbox blocks loopback unless a
# derivation asks for it; the tests and the DNS servers they query listen
# there.
{
  pkgs,
  lib,
  host,
}:

{
  name,
  setup,
  script,
  nativeBuildInputs ? [ ],
  cc ? false,
}:
(if cc then pkgs.runCommandCC else pkgs.runCommand) "ilnp-go-${name}"
  (
    {
      inherit nativeBuildInputs;
    }
    // lib.optionalAttrs host.isDarwin {
      __darwinAllowLocalNetworking = true;
    }
  )
  (
    setup
    + ''
      if ! bash -eo pipefail -c ${lib.escapeShellArg script} > $HOME/log 2>&1; then
        cat $HOME/log
        exit 1
      fi
      cp $HOME/log $out
    ''
  )
