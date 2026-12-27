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
  inherit (pkgs.stdenv.hostPlatform) isLinux isx86_64;
  # The handover guests use the x86_64 serial console and PCI topology, and
  # the lab runs them under KVM.
  kvmLab = isLinux && isx86_64;

  versions = import ./versions.nix { inherit pkgs; };
  stock = import ./kernel/ilnp.nix { inherit pkgs; };
  variant =
    args:
    import ./kernel/ilnp.nix (
      {
        inherit pkgs;
        packaged = true;
      }
      // args
    );
  enabled = variant { enabled = true; };
  disabled = variant { };
  kunitKernel = variant {
    enabled = true;
    kunit = true;
  };
  live = import ./microvms/live.nix { inherit pkgs; };
  # Pin the campaign inputs without retaining the checkout's build trees,
  # Git history or previous output links in the launcher's closure.
  campaignSource = lib.cleanSourceWith {
    inherit src;
    filter =
      path: type:
      let
        rel = lib.removePrefix "${toString src}/" (toString path);
      in
      lib.hasInfix "/" rel
      || !(
        rel == "build" || lib.hasPrefix "result" rel || (type == "directory" && lib.hasPrefix "." rel)
      );
  };
  lab = endpoint: makeLab endpoint null;
  makeLab =
    endpoint: debug:
    (import ./microvms/handover.nix {
      inherit pkgs;
      kernel = stock;
      development = {
        inherit binaries debug;
        kernel = endpoint;
        expectKunit = endpoint != enabled;
        probe = import ./kernel/selftest.nix { inherit pkgs; };
      }
      // lib.optionalAttrs (endpoint != kunitKernel) { inherit disabled; };
    })
    // {
      ilnpKernel =
        if debug != null then
          debug
        else if endpoint == kunitKernel then
          "kunit"
        else
          "enabled";
    };

  handover = lab enabled;
  campaignGoCheck = args: (mkGoCheck args).overrideAttrs live.stamp;
  wire = import ./microvms/wire.nix {
    inherit pkgs;
    mkGoCheck = campaignGoCheck;
    kernel = kunitKernel;
    lab = lab kunitKernel;
    scapy = checks.test-ilnpv6-scapy.overrideAttrs live.stamp;
  };
  kvm =
    contract:
    import ./microvms/kvm.nix {
      inherit
        pkgs
        handover
        stock
        enabled
        disabled
        contract
        ;
    };
  sanitizer =
    debug:
    variant {
      inherit debug;
      enabled = true;
      kunit = true;
    };
  debugBuilds = lib.genAttrs [ "kasan" "kcsan" ] (
    kind:
    let
      kernel = sanitizer kind;
    in
    {
      inherit kernel;
      runner = makeLab kernel kind;
    }
  );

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
  cross = import ./cross.nix {
    inherit pkgs lib mkGoCheck;
    inherit (goModules) vendoredSource;
  };
  pdnsTestServer = import ./apps/pdns-test-server.nix {
    inherit pkgs;
    inherit (upstream) pdnsPatched;
    namedConf = upstream.pdnsNamedConf;
  };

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
    // upstream.checks
    // cross.checks;

  suites = {
    test-ilnp-contract = kvm true;
    test-ilnp-wire = wire;
    test-ilnp-unit = import ./microvms/unit.nix {
      inherit pkgs wire;
      mkGoCheck = campaignGoCheck;
    };
    test-ilnp-locators = import ./microvms/locators.nix {
      inherit pkgs wire;
      lab = lab kunitKernel;
    };
    test-ilnp-sessions = import ./microvms/sessions.nix {
      inherit pkgs wire handover;
      lab = lab kunitKernel;
    };
    test-ilnp-delivery = import ./microvms/paths.nix {
      queued = true;
      inherit pkgs enabled handover;
      trace = binaries.ilnp-trace;
    };
    test-ilnp-paths = import ./microvms/paths.nix {
      inherit pkgs enabled handover;
      trace = binaries.ilnp-trace;
    };
    test-ilnp-tcp = import ./microvms/tcp.nix {
      inherit
        pkgs
        enabled
        kunitKernel
        handover
        ;
      lab = lab kunitKernel;
    };
  };

  mkApp = drv: {
    type = "app";
    program = lib.getExe drv;
  };
in
{
  packages =
    binaries
    // cross.packages
    // lib.optionalAttrs kvmLab suites
    // lib.optionalAttrs kvmLab {
      handover-stock = stock;
      handover-enabled = enabled;
      handover-disabled = disabled;
      handover-kunit = kunitKernel;
      test-ilnp-campaign = pkgs.writeShellApplication {
        name = "test-ilnp-campaign";
        runtimeInputs = [ pkgs.python3 ];
        text = ''
          exec python3 -B ${campaignSource}/nix/microvms/campaign.py "$@"
        '';
      };
      test-ilnp-fast = import ./microvms/fast.nix {
        inherit
          pkgs
          enabled
          kunitKernel
          handover
          ;
        lab = lab kunitKernel;
        trace = binaries.ilnp-trace;
      };
      test-ilnp-extended = import ./microvms/extended.nix {
        inherit pkgs handover suites;
        trace = binaries.ilnp-trace;
      };
      handover-kasan = debugBuilds.kasan.kernel;
      handover-kcsan = debugBuilds.kcsan.kernel;
      test-ilnp-soak = import ./microvms/soak.nix {
        inherit pkgs enabled handover;
        trace = binaries.ilnp-trace;
      };
      test-ilnp-debug = import ./microvms/debug.nix {
        inherit pkgs debugBuilds;
        trace = binaries.ilnp-trace;
      };
      test-handover-kunit = live.public (lab kunitKernel);
      test-handover-kasan = live.public debugBuilds.kasan.runner;
      test-handover-kcsan = live.public debugBuilds.kcsan.runner;
      handover-reference = import ./kernel/reference.nix { inherit pkgs; };
      test-handover-vm = live.public handover;
      test-handover-kvm = kvm false;
    }
    # The baselines unpack Linux trees, which need a case-sensitive file
    # system; nixpkgs marks PowerDNS broken on macOS.
    // lib.optionalAttrs isLinux {
      handover-baselines = import ./kernel/baselines.nix { inherit pkgs; };
      pdns-patched = upstream.pdnsPatched;
      pdns-test-server = pdnsTestServer;
    }
    // {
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

  apps =
    lib.optionalAttrs kvmLab { test-handover-vm = mkApp (live.public handover); }
    // lib.optionalAttrs isLinux { pdns-test-server = mkApp pdnsTestServer; }
    // {
      default = mkApp binaries.ilnp-lookup;
      ilnp-lookup = mkApp binaries.ilnp-lookup;
      fuzz-all = mkApp fuzzAll.script;
      dns-test-server = mkApp dnsTestServer;
      upstream-checkout = mkApp upstreamCheckout;
    };

  formatter = versions.nixfmt;
}
