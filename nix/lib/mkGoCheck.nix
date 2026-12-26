# nix/lib/mkGoCheck.nix
#
# One sandboxed Go check: copy the vendored source, set a writable HOME and
# build cache, run `script` from the tree root. cgo = true adds a C
# compiler (runCommandCC), which -race needs. `script` runs in its own
# bash with errexit and pipefail, so any failing command fails the check
# (errexit would be ignored inside `if ! ( ... )`). Output (stdout and
# stderr) becomes $out; on failure it is printed and the build fails.
# On macOS the sandbox blocks loopback unless a derivation asks for it; the
# tests and the DNS servers they query listen there.
{
  pkgs,
  vendoredSource,
}:

let
  versions = import ../versions.nix { inherit pkgs; };
in
{
  name,
  script,
  nativeBuildInputs ? [ ],
  cgo ? false,
}:
(if cgo then pkgs.runCommandCC else pkgs.runCommand) "ilnp-go-${name}"
  (
    {
      nativeBuildInputs = [ versions.go ] ++ nativeBuildInputs;
    }
    // pkgs.lib.optionalAttrs pkgs.stdenv.hostPlatform.isDarwin {
      __darwinAllowLocalNetworking = true;
    }
  )
  ''
    cp -r ${vendoredSource} ./src && chmod -R +w ./src
    cd ./src
    export HOME=$(mktemp -d)
    export GOCACHE=$HOME/go-cache
    export GOFLAGS=-mod=vendor
    export GOTOOLCHAIN=local
    export CGO_ENABLED=${if cgo then "1" else "0"}
    if ! bash -eo pipefail -c ${pkgs.lib.escapeShellArg script} > $HOME/log 2>&1; then
      cat $HOME/log
      exit 1
    fi
    cp $HOME/log $out
  ''
