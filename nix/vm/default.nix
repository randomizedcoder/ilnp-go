# nix/vm/default.nix
#
# `ilnp-vm`: one NixOS guest on the ILNP kernel, with the probes and tools
# on its PATH. For a machine that cannot run the handover lab (macOS), and
# for trying the socket options by hand on any machine.
#
#   macOS  vfkit (Virtualization.framework), aarch64 Linux guest
#   Linux  QEMU under KVM, guest of this machine's architecture
#
#   ilnp-vm        boots to a root shell on the console
#   ilnp-vm-check  boots, runs `ilnp-check` in the guest, powers off, and
#                  exits 0 only if every case passed
#
# `guest` is the scope of the Linux system the guest runs: its packages,
# kernel and tools. On Linux that is this scope; on macOS, the Linux of the
# same CPU, built by a Linux builder (nix/README.md, "ILNP VM").
#
# Returns { packages, apps }.
{
  pkgs,
  lib,
  host,
  microvm,
  guest,
}:

let
  # The lab's namespace exerciser, run unchanged inside this guest.
  stress = lib.fileset.toSource {
    root = ../microvms;
    fileset = ../microvms/stress.py;
  };

  nixos =
    selfCheck:
    guest.pkgs.nixos [
      microvm.nixosModules.microvm
      ./guest.nix
      {
        _module.args.ilnp = {
          inherit selfCheck;
          kernel = guest.kernel.kernels.vm;
          inherit (guest.kernel) probe;
          tools = lib.attrVals [ "ilnp-lookup" "ilnp-trace" "ilnp-probe" ] guest.binaries.packages;
          stress = "${stress}/stress.py";
        };
        microvm = {
          # The hypervisor runs on this machine, the guest's packages on
          # Linux.
          vmHostPackages = pkgs;
          hypervisor = if host.isDarwin then "vfkit" else "qemu";
        };
      }
    ];
  runner = selfCheck: (nixos selfCheck).config.microvm.declaredRunner;

  # The verdict comes from the guest's console: a hypervisor's exit status
  # says nothing about what ran inside.
  verdict = "ilnp-check: PASS";
in
lib.optionalAttrs (microvm != null && (host.isDarwin || host.isLinux)) rec {
  packages = {
    ilnp-vm = pkgs.writeShellApplication {
      name = "ilnp-vm";
      meta.description = "Boot NixOS on the ILNP kernel, to a root shell on the console";
      text = ''
        echo "ilnp-vm: booting. Type 'poweroff' in the guest to return here." >&2
        exec ${lib.getExe (runner false)} "$@"
      '';
    };
    ilnp-vm-check = pkgs.writeShellApplication {
      name = "ilnp-vm-check";
      meta.description = "Boot the ILNP guest, run ilnp-check in it, and report the verdict";
      runtimeInputs = [
        pkgs.coreutils
        pkgs.gnugrep
      ];
      text = ''
        log=$(mktemp)
        trap 'rm -f "$log"' EXIT
        run=(${lib.getExe (runner true)} "$@")
        ${lib.optionalString host.isDarwin ''
          # vfkit puts the console's stdin in raw mode, which needs a
          # terminal; script(1) lends it one.
          if ! [ -t 0 ]; then
            run=(/usr/bin/script -q /dev/null "''${run[@]}")
          fi
        ''}
        "''${run[@]}" | tee "$log" || true
        if grep -qF '${verdict}' "$log"; then
          exit 0
        fi
        echo "ilnp-vm-check: the guest did not report '${verdict}'" >&2
        exit 1
      '';
    };
  };
  apps = packages;
}
