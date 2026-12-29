# nix/vm/default.nix
#
# NixOS guests on the ILNP kernel, with the probes and tools on their
# PATH. For a machine that cannot run the handover lab (macOS), and for
# trying things by hand on any machine.
#
#   macOS  vfkit (Virtualization.framework), aarch64 Linux guest
#   Linux  QEMU under KVM, guest of this machine's architecture
#
#   ilnp-vm               boots to a root shell on the console
#   ilnp-vm-check         boots, runs `ilnp-check` in the guest, powers off,
#                         and exits 0 only if every case passed and the
#                         guest then ended by itself
#   ilnp-docker-vm        the same guest with the Docker daemon built from
#                         upstream/patches/moby, on a kernel Docker can use
#   ilnp-docker-vm-check  boots it, runs `ilnp-docker-check`, powers off, and
#                         exits 0 only if that passed
#
# `guest` is the scope of the Linux system the guest runs: its packages,
# kernel and tools. On Linux that is this scope; on macOS, the Linux of the
# same CPU, built by a Linux builder (nix/README.md, "ILNP VM").
#
# Returns { packages, checks, apps }.
{
  pkgs,
  lib,
  host,
  microvm,
  guest,
  mkLoggedCheck,
}:

let
  # The lab's namespace exerciser, run unchanged inside this guest.
  stress = lib.fileset.toSource {
    root = ../microvms;
    fileset = ../microvms/stress.py;
  };
  tools = lib.attrVals [ "ilnp-lookup" "ilnp-trace" "ilnp-probe" ] guest.binaries.packages;

  nixos =
    {
      modules ? [ ],
      ilnp,
    }:
    guest.pkgs.nixos (
      [
        microvm.nixosModules.microvm
        ./guest.nix
        {
          _module.args.ilnp = {
            inherit (guest.kernel) probe;
            inherit tools;
            stress = "${stress}/stress.py";
          }
          // ilnp;
          microvm = {
            # The hypervisor runs on this machine, the guest's packages on
            # Linux.
            vmHostPackages = pkgs;
            hypervisor = if host.isDarwin then "vfkit" else "qemu";
          };
        }
      ]
      ++ modules
    );
  runnerOf = system: system.config.microvm.declaredRunner;

  plain =
    selfCheck:
    runnerOf (nixos {
      ilnp = {
        inherit selfCheck;
        kernel = guest.kernel.kernels.vm;
      };
    });

  # The Docker guest. Its daemon is the patched one. The client is the
  # nixpkgs one: nixpkgs builds both in one derivation, which takes its
  # daemon from a `let`, so the two are joined here.
  moby = guest.upstream.packages.moby-patched;
  dockerPackage = guest.pkgs.symlinkJoin {
    pname = "docker-ilnp";
    inherit (moby) version;
    paths = [
      moby
      (guest.pkgs.docker_29.override { clientOnly = true; })
    ];
    meta.mainProgram = "docker";
  };
  # The kernel as moby judges it: for the guest, and for this machine,
  # where its table of cases runs as a check.
  kernelCheck =
    p:
    p.writeShellApplication {
      name = "ilnp-docker-kernel-check";
      runtimeInputs = [
        p.bash
        p.coreutils
        p.gawk
        p.gnugrep
        p.gnused
        p.gzip
      ];
      text = builtins.readFile ./docker-kernel-check.sh;
    };
  # A table of cases for one of the commands here: ./table-test.sh, which
  # the tables share, and then the rows.
  tableTest =
    command: rows: runtimeInputs:
    pkgs.writeShellApplication {
      name = "${command.name}-test";
      runtimeInputs = [
        command
        pkgs.coreutils
      ]
      ++ runtimeInputs;
      text = builtins.readFile ./table-test.sh + builtins.readFile rows;
    };
  kernelCheckTest = tableTest (kernelCheck pkgs) ./docker-kernel-check-test.sh [ ];
  # There is no registry in reach, so the image is built here and loaded
  # at boot.
  image = guest.pkgs.dockerTools.buildLayeredImage {
    name = "ilnp-test";
    tag = "latest";
    contents = tools ++ [ guest.pkgs.busybox ];
    config.Cmd = [
      "sleep"
      "infinity"
    ];
  };
  withDocker =
    selfCheck:
    runnerOf (nixos {
      modules = [ ./docker.nix ];
      ilnp = {
        # `ilnp-check` stays on the PATH. At boot only the Docker check
        # runs.
        selfCheck = false;
        kernel = guest.kernel.kernels.docker;
        docker = {
          inherit selfCheck image;
          package = dockerPackage;
          checkConfig = "${moby.src}/contrib/check-config.sh";
          kernelCheck = kernelCheck guest.pkgs;
        };
      };
    });

  # What the check of a guest makes of its runner: for the commands below,
  # and for its table of cases, which runs as a check.
  guestCheck = pkgs.writeShellApplication {
    name = "ilnp-guest-check";
    runtimeInputs = [
      pkgs.coreutils
      pkgs.gnugrep
    ];
    text = builtins.readFile ./guest-check.sh;
  };
  guestCheckTest = tableTest guestCheck ./guest-check-test.sh [
    pkgs.bash
    pkgs.findutils
  ];

  # A guest's two commands: the shell, and the check. The check passes
  # only if the guest's console has the verdict and the guest then ends by
  # itself within `limit` minutes: ./guest-check.sh.
  commands =
    {
      name,
      runner,
      check,
      limit,
      about,
    }:
    let
      verdict = "${check}: PASS";
    in
    {
      ${name} = pkgs.writeShellApplication {
        inherit name;
        meta.description = "Boot ${about}, to a root shell on the console";
        text = ''
          echo "${name}: booting. Type 'poweroff' in the guest to return here." >&2
          exec ${lib.getExe (runner false)} "$@"
        '';
      };
      "${name}-check" = pkgs.writeShellApplication {
        name = "${name}-check";
        meta.description = "Boot ${about}, run ${check} in it, and report the verdict";
        text = ''
          run=(${lib.getExe (runner true)} "$@")
          ${lib.optionalString host.isDarwin ''
            # vfkit puts the console's stdin in raw mode, which needs a
            # terminal; script(1) lends it one.
            if ! [ -t 0 ]; then
              run=(/usr/bin/script -q /dev/null "''${run[@]}")
            fi
          ''}
          exec ${lib.getExe guestCheck} ${name}-check '${verdict}' ${toString limit}m "''${run[@]}"
        '';
      };
    };
in
lib.optionalAttrs (microvm != null && (host.isDarwin || host.isLinux)) rec {
  packages =
    commands {
      name = "ilnp-vm";
      runner = plain;
      check = "ilnp-check";
      limit = 45;
      about = "NixOS on the ILNP kernel";
    }
    // commands {
      name = "ilnp-docker-vm";
      runner = withDocker;
      check = "ilnp-docker-check";
      limit = 90;
      about = "NixOS on the ILNP kernel with the patched Docker daemon";
    };
  checks.test-docker-kernel-check = mkLoggedCheck {
    name = "test-docker-kernel-check";
    setup = ''
      export HOME=$(mktemp -d)
    '';
    script = lib.getExe kernelCheckTest;
  };
  checks.test-guest-check = mkLoggedCheck {
    name = "test-guest-check";
    setup = ''
      export HOME=$(mktemp -d)
    '';
    script = lib.getExe guestCheckTest;
  };
  apps = packages;
}
