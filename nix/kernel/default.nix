# nix/kernel/default.nix
#
# The guest kernels of the handover lab, all built from the Linux pin in
# upstream/pins.json:
#
#   stock     unpatched
#   enabled   the ILNP series (upstream/patches/linux), CONFIG_IPV6_ILNP=y
#   disabled  the series, CONFIG_IPV6_ILNP off
#   kunit     enabled, plus the in-kernel unit tests
#   kasan, kcsan  kunit, plus a sanitizer and lock proving
#   vm        enabled, with the configuration NixOS needs (`ilnp-vm`, ../vm)
#   docker    vm, plus what the Docker daemon needs (`ilnp-docker-vm`)
#
# Returns { packages }, and for ../microvms and ./development.nix:
#
#   kernels    the set above
#   build      the builder behind them (./ilnp.nix)
#   configOf   a kernel's .config path
#   probe      the C selftest built from the patched tree
#   reference  the published 4.9.52 binaries
{
  lib,
  host,
  callWith,
}:

let
  # The files here also get the checked patch series by name.
  call = callWith { patchSeries = call ./series.nix { }; };

  build = call ./ilnp.nix { };
  packaged = args: build ({ packaged = true; } // args);
  sanitizer =
    debug:
    packaged {
      inherit debug;
      enabled = true;
      kunit = true;
    };
  kernels = {
    stock = build { };
    enabled = packaged { enabled = true; };
    disabled = packaged { };
    kunit = packaged {
      enabled = true;
      kunit = true;
    };
    kasan = sanitizer "kasan";
    kcsan = sanitizer "kcsan";
    vm = packaged {
      enabled = true;
      nixos = true;
    };
    docker = packaged {
      enabled = true;
      nixos = true;
      docker = true;
    };
  };
  reference = call ./reference.nix { };
in
{
  inherit kernels build reference;
  probe = call ./selftest.nix { };
  configOf = kernel: "${kernel.dev}/lib/modules/${kernel.modDirVersion}/build/.config";

  packages =
    lib.optionalAttrs host.kvm {
      handover-stock = kernels.stock;
      handover-enabled = kernels.enabled;
      handover-disabled = kernels.disabled;
      handover-kunit = kernels.kunit;
      handover-kasan = kernels.kasan;
      handover-kcsan = kernels.kcsan;
      handover-reference = reference;
    }
    # The baselines unpack Linux trees, which need a case-sensitive file
    # system.
    // lib.optionalAttrs host.isLinux {
      handover-baselines = call ./baselines.nix { };
      ilnp-vm-kernel = kernels.vm;
      ilnp-docker-kernel = kernels.docker;
    };
}
