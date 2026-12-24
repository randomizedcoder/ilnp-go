# nix/lib/goModules.nix
#
# The Go module dependencies as a vendor/ tree, and a writable copy of the
# source with it in place. Every sandboxed Go check builds from
# vendoredSource, so none of them needs the network.
{
  pkgs,
  src,
  goVendorHash,
}:

let
  versions = import ../versions.nix { inherit pkgs; };
  parent = versions.buildGoModule {
    pname = "ilnp-go";
    version = "vendored";
    inherit src;
    vendorHash = goVendorHash;
    env.CGO_ENABLED = "0";
    doCheck = false;
  };
in
{
  inherit (parent) goModules;
  vendoredSource = pkgs.runCommand "ilnp-go-vendored-source" { } ''
    cp -r ${src}/. $out
    chmod -R +w $out
    cp -r ${parent.goModules} $out/vendor
  '';
}
