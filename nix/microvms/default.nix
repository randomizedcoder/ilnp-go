# nix/microvms/default.nix
#
# The handover lab: three QEMU guests (router, client, server) under KVM,
# and the test suites that boot them. x86_64 Linux only.
#
#   test-handover-*   a runner to start by hand (`nix run`)
#   test-ilnp-<suite> one suite: its cached live runs and the report on them
#   test-ilnp-fast, -extended, -soak, -debug   the campaigns built from them
#
# The files here get the names in `shared` below on top of the scope, so a
# suite asks for `normal` or `kunit` and never builds a runner or a matrix
# for itself.
#
# Returns { packages, apps }, and mkRunner for ../kernel/development.nix.
# nix/README.md documents each target.
{
  pkgs,
  lib,
  src,
  host,
  callWith,
  kernel,
  binaries,
  goTests,
  mkGoCheck,
}:

let
  inherit (kernel.kernels) stock enabled disabled;
  kunitKernel = kernel.kernels.kunit;

  # The lock every live run holds, and the run id of a campaign.
  live = call ./live.nix { };

  # A runner boots the guests, here with `endpoint` as the client's and
  # server's kernel. `debug` names a sanitizer build.
  mkRunner = call ./handover.nix { };
  runnerFor =
    endpoint: debug:
    mkRunner {
      kernel = stock;
      development = {
        inherit debug;
        inherit (kernel) probe;
        binaries = binaries.packages;
        kernel = endpoint;
        expectKunit = endpoint != enabled;
      }
      // lib.optionalAttrs (endpoint != kunitKernel) { inherit disabled; };
    }
    // {
      ilnpKernel =
        if debug != null then
          debug
        else if endpoint == kunitKernel then
          "kunit"
        else
          "enabled";
    };
  handover = runnerFor enabled null;
  kunitRunner = runnerFor kunitKernel null;

  # A matrix names one cached live run per mode or scenario of a runner.
  matrixFor = call ./matrix.nix { };

  # What the files here get by name, on top of the scope.
  call = callWith shared;
  shared = {
    inherit (kernel) configOf reference;
    inherit
      stock
      enabled
      disabled
      kunitKernel
      live
      handover
      matrixFor
      suites
      debugBuilds
      ;
    trace = binaries.packages.ilnp-trace;
    normal = matrixFor handover;
    kunit = matrixFor kunitRunner;
    wire = suites.test-ilnp-wire;

    # The Python the report steps replay recorded runs with. Editing a
    # .nix file or a test here does not rerun them.
    reportScripts = lib.fileset.toSource {
      root = ./.;
      fileset = lib.fileset.fileFilter (file: file.hasExt "py" && !lib.hasPrefix "test_" file.name) ./.;
    };

    # Host-side checks recorded in a campaign. A new ILNP_RUN_ID reruns
    # them along with the live runs.
    campaignGoCheck = args: (mkGoCheck args).overrideAttrs live.stamp;
    scapy = goTests.checks.test-ilnpv6-scapy.overrideAttrs live.stamp;
  };

  debugBuilds = lib.genAttrs [ "kasan" "kcsan" ] (kind: {
    kernel = kernel.kernels.${kind};
    runner = runnerFor kernel.kernels.${kind} kind;
  });

  # Extended links every suite; optional regressions are separate packages.
  suites = {
    test-ilnp-contract = call ./kvm.nix { contract = true; };
    test-ilnp-wire = call ./wire.nix { };
    test-ilnp-unit = call ./unit.nix { };
    test-ilnp-locators = call ./locators.nix { };
    test-ilnp-sessions = call ./sessions.nix { };
    test-ilnp-delivery = call ./paths.nix { queued = true; };
    test-ilnp-paths = call ./paths.nix { };
    test-ilnp-tcp = call ./tcp.nix { };
  };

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
in
{
  inherit mkRunner;

  packages = lib.optionalAttrs host.kvm (
    suites
    // {
      test-ilnp-late-echo = call ./late.nix { };
      test-ilnp-campaign = pkgs.writeShellApplication {
        name = "test-ilnp-campaign";
        runtimeInputs = [ pkgs.python3 ];
        text = ''
          exec python3 -B ${campaignSource}/nix/microvms/campaign.py "$@"
        '';
      };
      test-ilnp-fast = call ./fast.nix { };
      test-ilnp-extended = call ./extended.nix { };
      test-ilnp-soak = call ./soak.nix { };
      test-ilnp-debug = call ./debug.nix { };
      test-handover-vm = live.public handover;
      test-handover-kunit = live.public kunitRunner;
      test-handover-kasan = live.public debugBuilds.kasan.runner;
      test-handover-kcsan = live.public debugBuilds.kcsan.runner;
      test-handover-kvm = call ./kvm.nix { };
    }
  );

  apps = lib.optionalAttrs host.kvm { test-handover-vm = live.public handover; };
}
