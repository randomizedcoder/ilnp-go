# nix/vm/guest.nix
#
# The NixOS module of the `ilnp-vm` guest. ./default.nix adds microvm.nix,
# the hypervisor, and `ilnp`:
#
#   kernel     the ILNP kernel (../kernel, the `vm` variant)
#   probe      the C probe from the patched tree (ilnp_tcp)
#   tools      the Go binaries: ilnp-lookup, ilnp-trace, ilnp-probe (whose
#              client dials the lab's DNS name, so by hand use ilnp_tcp)
#   stress     the lab's namespace exerciser (../microvms/stress.py)
#   selfCheck  run `ilnp-check` at boot, then power off
#
# Nothing persists: the root is a tmpfs, and the store is the host's, read
# only. There is no network device; the ILNP tests run between network
# namespaces inside the guest.
{
  config,
  lib,
  pkgs,
  ilnp,
  ...
}:

let
  ilnpTcp = pkgs.runCommand "ilnp_tcp" { } ''
    install -D ${ilnp.probe} "$out/bin/ilnp_tcp"
  '';

  # The checks the lab runs in one guest, with no router or second guest:
  # the socket contract case by case, then the namespace runs for both
  # nonce sizes.
  check = pkgs.writeShellApplication {
    name = "ilnp-check";
    runtimeInputs = [
      pkgs.python3
      pkgs.iproute2
      pkgs.ethtool
      pkgs.gzip
      pkgs.gnugrep
      pkgs.coreutils
      ilnpTcp
    ];
    text = ''
      log=$(mktemp)
      trap 'rm -f "$log"' EXIT
      # The probes report on stdout. stderr carries the namespace setup,
      # which only matters when a step fails.
      step() {
        if ! python3 -B ${ilnp.stress} "$@" 2> "$log"; then
          cat "$log" >&2
          echo "ilnp-check: FAIL (stress.py $*)" >&2
          exit 1
        fi
      }
      uname -srm
      zcat /proc/config.gz | grep -x 'CONFIG_IPV6_ILNP=y'
      mapfile -t cases < <(ilnp_tcp abi)
      for case in "''${cases[@]}"; do
        step abi "$case"
      done
      step
      echo "ilnp-check: PASS (''${#cases[@]} socket cases, namespace runs with 4 and 12 byte nonces)"
    '';
  };
in
{
  networking.hostName = "ilnp-vm";
  # Stateless: there is no earlier release to stay compatible with.
  system.stateVersion = config.system.nixos.release;

  boot.kernelPackages = pkgs.linuxPackagesFor ilnp.kernel;
  # The drivers microvm.nix asks the initrd to load are built in.
  boot.initrd.allowMissingModules = true;

  microvm = {
    vcpu = 2;
    mem = 1024;
    interfaces = [ ];
    # No control socket in the caller's directory: `poweroff` ends the guest.
    socket = null;
    shares = [
      {
        proto = if config.microvm.hypervisor == "vfkit" then "virtiofs" else "9p";
        tag = "ro-store";
        source = "/nix/store";
        readOnly = true;
        mountPoint = "/nix/.ro-store";
      }
    ];
  };

  # No network device, so nothing to filter; the rules would need netfilter
  # in the kernel.
  networking.firewall.enable = false;

  # A serial console only: no virtual terminal to set up.
  console.enable = false;
  services.getty.autologinUser = "root";
  users.motd = ''

    NixOS on Linux ${ilnp.kernel.version} with the ILNP series (CONFIG_IPV6_ILNP=y).

      ilnp-check    the socket contract cases and the namespace runs (seconds)
      ilnp_tcp      the C probe: `ilnp_tcp server|client <address> 4|12`;
                    `ilnp_tcp abi` lists the socket cases
      ilnp-lookup, ilnp-trace, ilnp-probe, ip, ethtool, tcpdump
      poweroff      leave the guest

    A session by hand is in nix/README.md, under "ILNP VM".

  '';

  environment.systemPackages = ilnp.tools ++ [
    check
    ilnpTcp
    pkgs.iproute2
    pkgs.ethtool
    pkgs.tcpdump
  ];
  systemd = {
    # The self-check owns the console, with no login shell beside its
    # output.
    targets.getty.enable = !ilnp.selfCheck;

    # stress.py starts the probe by this path, as in the lab's guests.
    tmpfiles.rules = [ "L+ /ilnp_tcp - - - - ${ilnp.probe}" ];

    services.ilnp-check = lib.mkIf ilnp.selfCheck {
      description = "ILNP checks, then power off";
      wantedBy = [ "multi-user.target" ];
      after = [ "systemd-tmpfiles-setup.service" ];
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
}
