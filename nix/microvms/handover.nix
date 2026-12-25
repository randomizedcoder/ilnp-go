{ pkgs, kernel }:
let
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
      ip link set lo up
      exec ${pkgs.python3}/bin/python3 -u ${./guest.py} ${role}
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
    exec python3 ${./runner.py} ${kernel}/bzImage ${image "router"}/initrd ${image "client"}/initrd ${image "server"}/initrd "$@"
  '';
}
