# nix/vm/docker.nix
#
# What `ilnp-docker-vm` adds to the `ilnp-vm` guest (./guest.nix): the
# Docker daemon built from upstream/patches/moby, on a kernel with what
# Docker needs. ./default.nix passes `ilnp.docker`:
#
#   package      the patched daemon with the docker client beside it
#   image        a dockerTools image with the probes, loaded at boot
#   checkConfig  moby's contrib/check-config.sh
#   kernelCheck  `ilnp-docker-kernel-check`, which reads that script's verdict
#   selfCheck    run `ilnp-docker-check` at boot, then power off
#
# The guest still has no network device. The images come from the store,
# and containers talk to each other over Docker's own bridges.
{
  lib,
  pkgs,
  ilnp,
  ...
}:

let
  inherit (ilnp) docker;
  image = "${docker.image.imageName}:${docker.image.imageTag}";

  check = pkgs.writeShellApplication {
    name = "ilnp-docker-check";
    runtimeInputs = [
      docker.package
      docker.kernelCheck
      pkgs.bash
      pkgs.coreutils
      pkgs.ethtool
      pkgs.gawk
      pkgs.gnugrep
      pkgs.gnused
      pkgs.gzip
      pkgs.iproute2
      pkgs.iptables
      pkgs.kmod
      pkgs.procps
      pkgs.tcpdump
      pkgs.util-linux
    ];
    runtimeEnv = {
      ILNP_IMAGE = image;
      CHECK_CONFIG = docker.checkConfig;
    };
    text = builtins.readFile ./docker-check.sh;
  };
in
{
  networking.hostName = lib.mkForce "ilnp-docker-vm";

  virtualisation.docker = {
    enable = true;
    inherit (docker) package;
  };

  # The images and the containers' layers are on the tmpfs root.
  # Not 2048: QEMU hangs at exactly 2 GB (microvm.nix issue 171).
  microvm.mem = lib.mkForce 3072;

  users.motd = ''
    Docker ${docker.package.version}, built from upstream/patches/moby.

      ilnp-docker-check   the kernel as Docker needs it, the daemon, one container
      docker              image ${image} is loaded: ilnp-probe, ilnp-lookup, busybox

    A network gets ILNP records in Docker's DNS with one option:

      docker network create --ipv6 -o com.docker.network.ilnp=true ilnp6

  '';

  environment.systemPackages = [
    check
    docker.kernelCheck
  ];

  systemd = {
    targets.getty.enable = lib.mkForce (!docker.selfCheck);

    services = {
      # There is no registry to pull from.
      ilnp-docker-images = {
        description = "Load the ILNP test image into Docker";
        wantedBy = [ "multi-user.target" ];
        requires = [ "docker.service" ];
        after = [ "docker.service" ];
        serviceConfig = {
          Type = "oneshot";
          RemainAfterExit = true;
          ExecStart = "${lib.getExe' docker.package "docker"} load --input ${docker.image}";
        };
      };

      ilnp-docker-check = lib.mkIf docker.selfCheck {
        description = "Docker on the ILNP kernel: checks, then power off";
        wantedBy = [ "multi-user.target" ];
        # Not `requires`: if the daemon or the image fails, the check must
        # still run, report it and power off.
        wants = [ "ilnp-docker-images.service" ];
        after = [ "ilnp-docker-images.service" ];
        serviceConfig = {
          Type = "oneshot";
          ExecStart = lib.getExe check;
          StandardOutput = "journal+console";
          StandardError = "journal+console";
        };
        # Power off whether or not the checks passed: the caller reads the
        # verdict from the console.
        unitConfig = {
          SuccessAction = "poweroff";
          FailureAction = "poweroff";
        };
      };
    };
  };
}
