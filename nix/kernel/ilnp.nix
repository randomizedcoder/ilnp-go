{
  pkgs,
  patches ? [ ],
  enabled ? false,
  kunit ? false,
}:
let
  pin = (builtins.fromJSON (builtins.readFile ../../upstream/pins.json)).linux;
in
pkgs.buildLinux {
  inherit (pin) version;
  modDirVersion = "7.4.0";
  src = pkgs.fetchurl { inherit (pin) url hash; };
  kernelPatches = patches;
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
    // pkgs.lib.optionalAttrs (patches != [ ]) {
      IPV6_ILNP = if enabled then yes else no;
    }
    // pkgs.lib.optionalAttrs kunit {
      KUNIT = yes;
      IPV6_ILNP_KUNIT_TEST = yes;
    };
}
