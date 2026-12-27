# nix/lib/mkGoBinary.nix
#
# Builds one Go binary from ./<subPath> with the pinned toolchain. Returns a
# builder: mkGoBinary { name, subPath ?, version ?, stripped ? }
#
# Parameters:
#   name     binary name; also the default subPath "cmd/<name>"
#   subPath  package directory of the main package
#   version  stamped into main.version via -ldflags -X
#   stripped drop the symbol table and DWARF (-s -w); default true
#
{
  lib,
  versions,
  goSrc,
}:

{
  name,
  subPath ? "cmd/${name}",
  version ? versions.ilnpVersion,
  stripped ? true,
}:
versions.buildGoModule {
  pname = name;
  inherit version;
  src = goSrc;
  vendorHash = versions.goVendorHash;
  subPackages = [ subPath ];
  env.CGO_ENABLED = "0";
  ldflags =
    lib.optionals stripped [
      "-s"
      "-w"
    ]
    ++ [ "-X main.version=${version}" ];
  # Tests run as separate checks (nix/tests), not inside every build.
  doCheck = false;
  meta = {
    description = "ilnp-go ${name}";
    license = lib.licenses.mit;
    mainProgram = name;
    platforms = lib.platforms.linux ++ lib.platforms.darwin;
  };
}
