# nix/lib/mkGoCheck.nix
#
# One sandboxed Go check over this module. Returns a builder:
#
#   mkGoCheck { name, script, nativeBuildInputs ? [ ], cgo ? false }
#
# It copies the vendored source (no network needed), sets a writable HOME
# and build cache, and runs `script` from the tree root with the pinned Go.
# cgo = true adds a C compiler, which -race needs. See ./mkLoggedCheck.nix
# for how `script` runs and what becomes of its output.
{
  versions,
  goModules,
  mkLoggedCheck,
}:

{
  name,
  script,
  nativeBuildInputs ? [ ],
  cgo ? false,
}:
mkLoggedCheck {
  inherit name script;
  cc = cgo;
  nativeBuildInputs = [ versions.go ] ++ nativeBuildInputs;
  setup = ''
    cp -r ${goModules.vendoredSource} ./src && chmod -R +w ./src
    cd ./src
    export HOME=$(mktemp -d)
    export GOCACHE=$HOME/go-cache
    export GOFLAGS=-mod=vendor
    export GOTOOLCHAIN=local
    export CGO_ENABLED=${if cgo then "1" else "0"}
  '';
}
