# nix/default.nix
#
# Aggregator. Returns the per-system attribute set consumed by flake.nix.
#
{
  pkgs,
  lib,
  src,
}:

let
  versions = import ./versions.nix { inherit pkgs; };

  # The tree less the files no Go build reads, so a docs- or Nix-only change
  # leaves the Go checks cached. Repo-wide checks (nix-fmt, statix, deadnix)
  # keep the full `src`.
  goSrc = import ./lib/goSource.nix { inherit lib src; };
  goModules = import ./lib/goModules.nix {
    inherit pkgs;
    src = goSrc;
    inherit (versions) goVendorHash;
  };
  mkGoCheck = import ./lib/mkGoCheck.nix {
    inherit pkgs;
    inherit (goModules) vendoredSource;
  };

  binaries = import ./binaries.nix {
    inherit pkgs lib;
    src = goSrc;
    inherit (versions) goVendorHash;
  };

  fuzzAll = import ./fuzz-all.nix { inherit pkgs mkGoCheck; };
  dnsTestServer = import ./apps/dns-test-server.nix { inherit pkgs; };
  upstreamCheckout = import ./apps/upstream-checkout.nix { inherit pkgs; };
  upstream = import ./upstream { inherit pkgs lib mkGoCheck; };

  checks =
    import ./checks {
      inherit pkgs src mkGoCheck;
    }
    // import ./tests {
      inherit pkgs mkGoCheck;
      fuzzCheck = fuzzAll.check;
      knotConf = ./scripts/knot.conf.in;
      zoneFile = "${src}/testdata/zones/ilnp.test.zone";
      ilnpv6Testdata = "${goSrc}/ilnpv6/testdata";
    }
    // upstream.checks;

  mkApp = drv: {
    type = "app";
    program = lib.getExe drv;
  };
in
{
  packages = binaries // {
    default = binaries.ilnp-lookup;
    inherit (goModules) vendoredSource;
    fuzz-all = fuzzAll.script;
    dns-test-server = dnsTestServer;
    upstream-checkout = upstreamCheckout;
    x-net-patched = upstream.xnetPatched;
    go-patched = upstream.goPatched;
  };

  devShells.default = import ./devshell.nix {
    inherit pkgs;
    extraPackages = [
      binaries.ilnp-lookup
      fuzzAll.script
      dnsTestServer
      upstreamCheckout
    ];
  };

  inherit checks;

  apps = {
    default = mkApp binaries.ilnp-lookup;
    ilnp-lookup = mkApp binaries.ilnp-lookup;
    fuzz-all = mkApp fuzzAll.script;
    dns-test-server = mkApp dnsTestServer;
    upstream-checkout = mkApp upstreamCheckout;
  };

  formatter = versions.nixfmt;
}
