{
  pkgs,
  patches ? [ ],
  enabled ? false,
  kunit ? false,
  packaged ? false,
  debug ? null,
}:
let
  pin = (builtins.fromJSON (builtins.readFile ../../upstream/pins.json)).linux;
  series = if packaged then import ./series.nix { inherit (pkgs) lib; } else patches;
  kernel = pkgs.buildLinux {
    inherit (pin) version;
    modDirVersion = "7.4.0";
    src = pkgs.fetchurl { inherit (pin) url hash; };
    kernelPatches = series;
    autoModules = false;
    enableCommonConfig = false;
    defconfig = "x86_64_defconfig";
    structuredExtraConfig =
      with pkgs.lib.kernel;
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
      // pkgs.lib.optionalAttrs (series != [ ]) {
        IPV6_ILNP = if enabled then yes else no;
      }
      // pkgs.lib.optionalAttrs kunit {
        KUNIT = yes;
        IPV6_ILNP_KUNIT_TEST = yes;
      }
      // pkgs.lib.optionalAttrs (debug != null) {
        DEBUG_KERNEL = yes;
        PROVE_LOCKING = yes;
      }
      // pkgs.lib.optionalAttrs (debug == "kasan") { KASAN = yes; }
      // pkgs.lib.optionalAttrs (debug == "kcsan") { KCSAN = yes; };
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
