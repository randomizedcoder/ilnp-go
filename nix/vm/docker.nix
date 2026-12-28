# nix/vm/docker.nix
#
# What `ilnp-docker-vm` adds to the `ilnp-vm` guest (./guest.nix): the
# Docker daemon built from upstream/patches/moby, on a kernel with what
# Docker needs. ./default.nix passes `ilnp.docker`:
#
#   package      the patched daemon with the docker client beside it
#   image        a dockerTools image with the probes, loaded at boot
#   checkConfig  moby's contrib/check-config.sh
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
      pkgs.bash
      pkgs.coreutils
      pkgs.gnugrep
      pkgs.gnused
      pkgs.gzip
      pkgs.kmod
    ];
    text = ''
      fail() {
        echo "ilnp-docker-check: FAIL ($*)" >&2
        exit 1
      }
      uname -srm
      zcat /proc/config.gz | grep -x 'CONFIG_IPV6_ILNP=y'

      # The kernel, as moby judges it: nothing under "Generally Necessary"
      # may be missing. The script's exit status also counts its optional
      # features, so read the section.
      necessary=$(bash ${docker.checkConfig} 2>&1 | sed 's/\x1b\[[0-9;]*m//g' \
        | sed -n '/^Generally Necessary:/,/^$/p')
      echo "$necessary"
      if grep -q 'missing' <<<"$necessary"; then
        fail "the kernel lacks something Docker needs"
      fi
      grep -q 'cgroup hierarchy: cgroupv2' <<<"$necessary" || fail "no cgroup v2 hierarchy"

      docker version --format 'daemon {{.Server.Version}}, client {{.Client.Version}}'
      docker info --format 'storage {{.Driver}}, cgroup {{.CgroupDriver}} v{{.CgroupVersion}}, kernel {{.KernelVersion}}'
      docker image inspect --format 'image {{index .RepoTags 0}}' ${image}

      # A container from the loaded image, on the guest's kernel.
      inside=$(docker run --rm --network none ${image} uname -r)
      [[ $inside == "$(uname -r)" ]] || fail "the container reports kernel '$inside'"
      echo "container: kernel $inside"

      echo "ilnp-docker-check: PASS (kernel accepted by check-config.sh, daemon $(docker version --format '{{.Server.Version}}'), a container ran)"
    '';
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

  environment.systemPackages = [ check ];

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
