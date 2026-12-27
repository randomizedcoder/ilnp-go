# nix/microvms/handover.nix
#
# The lab runner, `test-handover-vm`: runner.py with the kernels and the
# three guest images (router, client, server; an initrd each, with guest.py
# as /init) it boots under QEMU, plus the two reference guests.
#
#   kernel       the router's kernel, and the endpoints' when there is no
#                `development`
#   development  the endpoints' kernel and what their guests need: kernel,
#                probe, binaries, and optionally disabled, debug, expectKunit
#
# Returns a function from those two to the runner.
{
  pkgs,
  lib,
  versions,
  reference,
}:

{
  kernel,
  development ? null,
}:
let
  # Python resolves /tcp_guest.py through its symlink before importing stress.
  guestScripts = lib.fileset.toSource {
    root = ./.;
    fileset = lib.fileset.unions [
      ./stress.py
      ./tcp_guest.py
    ];
  };
  scripts = lib.fileset.toSource {
    root = ./.;
    fileset = lib.fileset.unions [
      ./runner.py
      ./conditions.py
      ./cycles.py
      ./delivery.py
      ./late_echo.py
      ./probe_log.py
      ./recovery.py
      ./path_matrix.py
      ./routed_mtu.py
      ./soak.py
      ./tcp_matrix.py
    ];
  };
  knotConfig = pkgs.replaceVars ../scripts/knot.conf.in {
    ZONEFILE = ../../testdata/zones/ilnp.test.zone;
    RUNDIR = "/run";
    LISTEN = "127.0.0.1@5353";
  };
  init =
    role:
    pkgs.writeShellScript "handover-init-${role}" ''
      set -eu
      export PATH=${
        lib.makeBinPath [
          pkgs.iproute2
          pkgs.ethtool
          pkgs.radvd
          pkgs.busybox
        ]
      }
      mkdir -p /dev /proc /sys /run /tmp /etc /var
      mount -t devtmpfs devtmpfs /dev
      mount -t proc proc /proc
      mount -t sysfs sysfs /sys
      ln -s /run /var/run
      echo root:x:0:0:root:/:/bin/sh > /etc/passwd
      ${lib.optionalString (lib.hasPrefix "reference-" role) ''
        ln -s ${reference}/guest /reference
        for module in virtio virtio_ring virtio_pci virtio_net; do
          insmod "/reference/$module.ko"
        done
        echo 'hosts: files' > /etc/nsswitch.conf
        echo '2001-db8-1140-1000.14+4fff+ff20+ee64 ilnp-server' > /etc/hosts
      ''}
      ip link set lo up
      ${lib.optionalString
        (
          development != null
          && builtins.elem role [
            "client"
            "server"
          ]
        )
        ''
          ln -s ${guestScripts}/stress.py /stress.py
          ln -s ${guestScripts}/tcp_guest.py /tcp_guest.py
          ln -s ${development.probe} /ilnp_tcp
          ln -s ${lib.getExe development.binaries.ilnp-probe} /ilnp-probe
          ${lib.optionalString (role == "client") ''
            # Serialize early DNS logs with KTAP. Direct ttyS0 writes can
            # split the kernel's last records while the console drains.
            ${lib.getExe' versions.knot "knotd"} -c ${knotConfig} >/dev/kmsg 2>&1 &
          ''}
        ''
      }
      exec ${pkgs.python3}/bin/python3 -u ${./guest.py} ${lib.removePrefix "reference-" role}
    '';
  image =
    role:
    pkgs.makeInitrd {
      name = "handover-${role}";
      # These images are unpacked on every boot. Keep gzip for Linux 4.x.
      compressor = if lib.hasPrefix "reference-" role then "gzip" else "zstd";
      compressorArgs = [ "-1" ];
      contents = [
        {
          object = init role;
          symlink = "/init";
        }
      ];
    };
in
pkgs.writeShellApplication {
  name = "test-handover-vm";
  runtimeInputs = [
    pkgs.qemu_kvm
    pkgs.python3
    pkgs.tcpdump
  ];
  text = ''
    ${lib.optionalString (development != null) ''
      ${lib.optionalString (development ? disabled) ''
        export ILNP_DISABLED_KERNEL=${development.disabled}/bzImage
      ''}
      export ILNP_EXPECT_KUNIT=${if development.expectKunit or false then "1" else "0"}
      ${lib.optionalString (development.debug or null != null) ''
        export ILNP_DEBUG_KERNEL=${development.debug}
      ''}
      export ILNP_TRACE=${lib.getExe development.binaries.ilnp-trace}
      export ILNP_DEV_KERNEL=${development.kernel}/bzImage
    ''}
    exec python3 -B ${scripts}/runner.py ${kernel}/bzImage ${image "router"}/initrd ${image "client"}/initrd ${image "server"}/initrd \
      ${reference}/bzImage ${image "reference-client"}/initrd ${image "reference-server"}/initrd "$@"
  '';
}
