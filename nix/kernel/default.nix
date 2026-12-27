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
#
# Returns { packages }, and for ../microvms: kernels (the set above), probe
# (the C selftest built from the patched tree) and reference (the published
# 4.9.52 binaries).
{
  pkgs,
  lib,
  host,
}:

let
  build = import ./ilnp.nix;
  variant =
    args:
    build (
      {
        inherit pkgs;
        packaged = true;
      }
      // args
    );
  sanitizer =
    debug:
    variant {
      inherit debug;
      enabled = true;
      kunit = true;
    };
  kernels = {
    stock = build { inherit pkgs; };
    enabled = variant { enabled = true; };
    disabled = variant { };
    kunit = variant {
      enabled = true;
      kunit = true;
    };
    kasan = sanitizer "kasan";
    kcsan = sanitizer "kcsan";
  };
  reference = import ./reference.nix { inherit pkgs; };
in
{
  inherit kernels reference;
  probe = import ./selftest.nix { inherit pkgs; };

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
      handover-baselines = import ./baselines.nix { inherit pkgs; };
    };
}
