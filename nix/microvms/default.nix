# nix/microvms/default.nix
#
# The handover lab: three QEMU guests (router, client, server) under KVM,
# and the test suites that boot them. x86_64 Linux only.
#
#   test-handover-*   a runner to start by hand (`nix run`)
#   test-ilnp-<suite> one suite: its cached live runs and the report on them
#   test-ilnp-fast, -extended, -soak, -debug   the campaigns built from them
#
# Returns { packages, apps }. nix/README.md documents each target.
{
  pkgs,
  lib,
  src,
  host,
  kernel,
  binaries,
  goTests,
  mkGoCheck,
}:

let
  inherit (kernel.kernels) stock enabled disabled;
  kunitKernel = kernel.kernels.kunit;
  trace = binaries.packages.ilnp-trace;

  live = import ./live.nix { inherit pkgs; };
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
    (import ./handover.nix {
      inherit pkgs;
      kernel = stock;
      development = {
        inherit debug;
        inherit (kernel) probe;
        binaries = binaries.packages;
        kernel = endpoint;
        expectKunit = endpoint != enabled;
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
  wire = import ./wire.nix {
    inherit pkgs;
    mkGoCheck = campaignGoCheck;
    kernel = kunitKernel;
    lab = lab kunitKernel;
    scapy = goTests.checks.test-ilnpv6-scapy.overrideAttrs live.stamp;
  };
  kvm =
    contract:
    import ./kvm.nix {
      inherit
        pkgs
        handover
        stock
        enabled
        disabled
        contract
        ;
    };
  debugBuilds = lib.genAttrs [ "kasan" "kcsan" ] (kind: {
    kernel = kernel.kernels.${kind};
    runner = makeLab kernel.kernels.${kind} kind;
  });

  suites = {
    test-ilnp-contract = kvm true;
    test-ilnp-wire = wire;
    test-ilnp-unit = import ./unit.nix {
      inherit pkgs wire;
      mkGoCheck = campaignGoCheck;
    };
    test-ilnp-locators = import ./locators.nix {
      inherit pkgs wire;
      lab = lab kunitKernel;
    };
    test-ilnp-sessions = import ./sessions.nix {
      inherit pkgs wire handover;
      lab = lab kunitKernel;
    };
    test-ilnp-delivery = import ./paths.nix {
      queued = true;
      inherit
        pkgs
        enabled
        handover
        trace
        ;
    };
    test-ilnp-paths = import ./paths.nix {
      inherit
        pkgs
        enabled
        handover
        trace
        ;
    };
    test-ilnp-tcp = import ./tcp.nix {
      inherit
        pkgs
        enabled
        kunitKernel
        handover
        ;
      lab = lab kunitKernel;
    };
  };
in
{
  packages = lib.optionalAttrs host.kvm (
    suites
    // {
      test-ilnp-campaign = pkgs.writeShellApplication {
        name = "test-ilnp-campaign";
        runtimeInputs = [ pkgs.python3 ];
        text = ''
          exec python3 -B ${campaignSource}/nix/microvms/campaign.py "$@"
        '';
      };
      test-ilnp-fast = import ./fast.nix {
        inherit
          pkgs
          enabled
          kunitKernel
          handover
          trace
          ;
        lab = lab kunitKernel;
      };
      test-ilnp-extended = import ./extended.nix {
        inherit
          pkgs
          handover
          suites
          trace
          ;
      };
      test-ilnp-soak = import ./soak.nix {
        inherit
          pkgs
          enabled
          handover
          trace
          ;
      };
      test-ilnp-debug = import ./debug.nix {
        inherit pkgs debugBuilds trace;
      };
      test-handover-vm = live.public handover;
      test-handover-kunit = live.public (lab kunitKernel);
      test-handover-kasan = live.public debugBuilds.kasan.runner;
      test-handover-kcsan = live.public debugBuilds.kcsan.runner;
      test-handover-kvm = kvm false;
    }
  );

  apps = lib.optionalAttrs host.kvm { test-handover-vm = live.public handover; };
}
