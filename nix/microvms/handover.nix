{
  pkgs,
  kernel,
  development ? null,
}:
let
  reference = import ../kernel/reference.nix { inherit pkgs; };
  init =
    role:
    pkgs.writeShellScript "handover-init-${role}" ''
      set -eu
      export PATH=${
        pkgs.lib.makeBinPath [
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
      ${pkgs.lib.optionalString (pkgs.lib.hasPrefix "reference-" role) ''
        ln -s ${reference}/guest /reference
        for module in virtio virtio_ring virtio_pci virtio_net; do
          insmod "/reference/$module.ko"
        done
        echo 'hosts: files' > /etc/nsswitch.conf
        echo '2001-db8-1140-1000.14+4fff+ff20+ee64 ilnp-server' > /etc/hosts
      ''}
      ${pkgs.lib.optionalString (development != null && role != "router") ''
        ln -s ${development.probe} /ilnp_tcp
      ''}
      ip link set lo up
      exec ${pkgs.python3}/bin/python3 -u ${./guest.py} ${pkgs.lib.removePrefix "reference-" role}
    '';
  image =
    role:
    pkgs.makeInitrd {
      name = "handover-${role}";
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
    ${pkgs.lib.optionalString (development != null) ''
      export ILNP_DEV_KERNEL=${development.kernel}/bzImage
    ''}
    exec python3 ${./runner.py} ${kernel}/bzImage ${image "router"}/initrd ${image "client"}/initrd ${image "server"}/initrd \
      ${reference}/bzImage ${image "reference-client"}/initrd ${image "reference-server"}/initrd "$@"
  '';
}
