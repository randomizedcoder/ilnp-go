# nix/kernel/ilnp.nix
#
# The guest kernel builder: the pinned Linux with a small x86_64 config for
# the lab's QEMU guests. ./default.nix names the variants built with it.
#
#   patches   a patch list to apply as given (./development.nix)
#   packaged  apply the reviewed series instead, with no fuzz, and check
#             the patched files against upstream/patches/linux/files.sha256
#   enabled   CONFIG_IPV6_ILNP=y (off otherwise, when a series is applied)
#   kunit     add the in-kernel unit tests
#   debug     "kasan" or "kcsan": that sanitizer, plus lock proving
#
# Returns a function from those options to a kernel.
{
  pkgs,
  lib,
  pins,
  fetchPin,
  patchSeries,
}:

{
  patches ? [ ],
  enabled ? false,
  kunit ? false,
  packaged ? false,
  debug ? null,
}:
let
  series = if packaged then patchSeries else patches;
  kernel = pkgs.buildLinux {
    inherit (pins.linux) version;
    modDirVersion = lib.versions.pad 3 pins.linux.version;
    src = fetchPin "linux";
    kernelPatches = series;
    autoModules = false;
    enableCommonConfig = false;
    defconfig = "x86_64_defconfig";
    structuredExtraConfig =
      with lib.kernel;
      {
        NET_NS = yes;
        IPV6 = yes;
        IPV6_MULTIPLE_TABLES = yes;
        VETH = yes;
        PACKET = yes;
        VIRTIO_PCI = yes;
        VIRTIO_NET = yes;
        DEVTMPFS = yes;
        BLK_DEV_INITRD = yes;
        RD_GZIP = yes;
        SERIAL_8250_CONSOLE = yes;
      }
      // lib.optionalAttrs (series != [ ]) {
        IPV6_ILNP = if enabled then yes else no;
      }
      // lib.optionalAttrs kunit {
        KUNIT = yes;
        IPV6_ILNP_KUNIT_TEST = yes;
      }
      // lib.optionalAttrs (debug != null) {
        DEBUG_KERNEL = yes;
        PROVE_LOCKING = yes;
      }
      // lib.optionalAttrs (debug == "kasan") { KASAN = yes; }
      // lib.optionalAttrs (debug == "kcsan") { KCSAN = yes; };
  };
in
if !packaged then
  kernel
else
  kernel.overrideAttrs (old: {
    patchFlags = [
      "-p1"
      "--fuzz=0"
    ];
    postPatch = (old.postPatch or "") + ''
      sha256sum --check ${../../upstream/patches/linux/files.sha256}
    '';
  })
