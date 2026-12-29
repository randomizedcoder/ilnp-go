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
#   nixos     the kernel of `ilnp-vm` (../vm): this architecture's defconfig
#             plus what NixOS and its hypervisors need, all built in
#   docker    with nixos: what the Docker daemon needs as well, as moby's
#             contrib/check-config.sh lists it (`ilnp-docker-vm`, ../vm)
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
  nixos ? false,
  docker ? false,
}:
assert lib.assertMsg (
  docker -> nixos
) "nix/kernel/ilnp.nix: `docker` adds to the `nixos` kernel, so it needs `nixos = true`";
let
  series = if packaged then patchSeries else patches;
  kernel = pkgs.buildLinux {
    inherit (pins.linux) version;
    modDirVersion = lib.versions.pad 3 pins.linux.version;
    src = fetchPin "linux";
    kernelPatches = series;
    autoModules = false;
    enableCommonConfig = false;
    defconfig = if nixos then "defconfig" else "x86_64_defconfig";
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
      // lib.optionalAttrs (debug == "kcsan") { KCSAN = yes; }
      // lib.optionalAttrs nixos (
        {
          # systemd, as nixos/modules/system/boot/systemd.nix requires.
          CGROUPS = yes;
          CGROUP_BPF = yes;
          BPF_SYSCALL = yes;
          AUTOFS_FS = yes;
          FHANDLE = yes;
          SECCOMP = yes;
          TMPFS_POSIX_ACL = yes;
          TMPFS_XATTR = yes;
          CRYPTO_USER_API_HASH = yes;
          RD_ZSTD = yes;
          # vfkit and QEMU: the console, and the host's /nix/store as a
          # share (virtiofs on macOS, 9p on Linux).
          VIRTIO_MMIO = yes;
          VIRTIO_BLK = yes;
          VIRTIO_CONSOLE = yes;
          HW_RANDOM_VIRTIO = yes;
          FUSE_FS = yes;
          VIRTIO_FS = yes;
          NET_9P = yes;
          NET_9P_VIRTIO = yes;
          "9P_FS" = yes;
          OVERLAY_FS = yes;
          # The lab's guest scripts clear tcp_syncookies, which x86_64's
          # defconfig provides and arm64's does not.
          SYN_COOKIES = yes;
          # `zcat /proc/config.gz` shows CONFIG_IPV6_ILNP inside the guest.
          IKCONFIG = yes;
          IKCONFIG_PROC = yes;
        }
        // lib.optionalAttrs pkgs.stdenv.hostPlatform.isx86_64 {
          # QEMU's microvm machine has no PIT or PIC: the guest takes its
          # clock from KVM.
          HYPERVISOR_GUEST = yes;
          PARAVIRT = yes;
          KVM_GUEST = yes;
          X86_X2APIC = yes;
        }
        // lib.optionalAttrs docker {
          # The memory controller. The others are in the defconfig.
          MEMCG = yes;
          # A bridge per network, and its packets through netfilter.
          BRIDGE = yes;
          BRIDGE_NETFILTER = yes;
          # The matches and targets of the daemon's rules.
          NETFILTER_ADVANCED = yes;
          NETFILTER_XT_MATCH_ADDRTYPE = yes;
          NETFILTER_XT_MATCH_COMMENT = yes;
          NETFILTER_XT_MATCH_CONNTRACK = yes;
          NETFILTER_XT_MATCH_IPVS = yes;
          NETFILTER_XT_MARK = yes;
          NETFILTER_XT_NAT = yes;
          NETFILTER_XT_TARGET_MASQUERADE = yes;
          IP_VS = yes;
          # NixOS's iptables is the front end of nf_tables.
          NF_TABLES = yes;
          NF_TABLES_INET = yes;
          NF_TABLES_IPV4 = yes;
          NF_TABLES_IPV6 = yes;
          NFT_COMPAT = yes;
          NFT_CT = yes;
          NFT_MASQ = yes;
          NFT_NAT = yes;
          NFT_REJECT = yes;
          # The tables of the older front end, which the check asks for.
          NETFILTER_XTABLES_LEGACY = yes;
          IP_NF_IPTABLES_LEGACY = yes;
          IP_NF_FILTER = yes;
          IP_NF_MANGLE = yes;
          IP_NF_NAT = yes;
          IP_NF_RAW = yes;
          IP_NF_TARGET_MASQUERADE = yes;
          IP6_NF_IPTABLES_LEGACY = yes;
          IP6_NF_FILTER = yes;
          IP6_NF_MANGLE = yes;
          IP6_NF_NAT = yes;
          IP6_NF_RAW = yes;
          IP6_NF_TARGET_MASQUERADE = yes;
        }
        // lib.optionalAttrs (docker && pkgs.stdenv.hostPlatform.isAarch64) {
          # arm64's defconfig has these as modules, which would hold what
          # depends on them to a module too.
          NF_CONNTRACK = yes;
          NF_NAT = yes;
          NETFILTER_XTABLES = yes;
          IP_NF_IPTABLES = yes;
          IP6_NF_IPTABLES = yes;
          # Kconfig asks about these three before it asks about what they
          # depend on, which is still a module then. The guest loads them.
          BRIDGE_NETFILTER = module;
          NFT_COMPAT = module;
          NETFILTER_XT_MATCH_IPVS = module;
        }
      );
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
