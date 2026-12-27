# nix/lib/goModules.nix
#
# The Go module dependencies as a vendor/ tree, and a writable copy of the
# source with it in place. Every sandboxed Go check builds from
# vendoredSource, so none of them needs the network.
#
# Returns { goModules, vendoredSource }.
{
  pkgs,
  versions,
  goSrc,
}:

let
  parent = versions.buildGoModule {
    pname = "ilnp-go";
    version = "vendored";
    src = goSrc;
    vendorHash = versions.goVendorHash;
    env.CGO_ENABLED = "0";
    doCheck = false;
  };
in
{
  inherit (parent) goModules;
  vendoredSource = pkgs.runCommand "ilnp-go-vendored-source" { } ''
    cp -r ${goSrc}/. $out
    chmod -R +w $out
    cp -r ${parent.goModules} $out/vendor
  '';
}
