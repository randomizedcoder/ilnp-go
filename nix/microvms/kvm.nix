# nix/microvms/kvm.nix
#
# Two targets from one file. Both record the build (pins, compiler, kernel
# configs and hashes) and check the three kernels differ only in
# CONFIG_IPV6_ILNP.
#
#   test-handover-kvm   boots the IPv6 and ILNP handovers in one live run
#   test-ilnp-contract  (contract = true) collects five cached runs and
#                       checks them against the plan with contract.py
#
# Explicit KVM targets. Never depend on them from ordinary flake checks.
{
  pkgs,
  lib,
  pins,
  versions,
  live,
  normal,
  handover,
  stock,
  enabled,
  disabled,
  configOf,
  reportScripts,
  contract ? false,
}:
let
  inherit (normal) mode;
  run = if contract then pkgs.runCommand else live.run;
  variants = { inherit stock enabled disabled; };
  metadata = pkgs.writeText "ilnp-build.json" (
    builtins.toJSON {
      inherit (pins) linux;
      nixpkgs = (lib.importJSON ../../flake.lock).nodes.nixpkgs.locked.rev;
      inherit (pkgs.stdenv.cc) version;
      go = versions.go.version;
      kernels = lib.mapAttrs (_: toString) variants;
    }
  );
in
run (if contract then "ilnp-contract-kvm" else "ilnp-handover-kvm")
  (lib.optionalAttrs (!contract) {
    nativeBuildInputs = [ handover ];
  })
  ''
    mkdir -p "$out"
    cp ${metadata} "$out/build.json"
    cp -r ${../../upstream/patches/linux} "$out/series"
    ${lib.concatStringsSep "\n" (
      lib.mapAttrsToList (name: kernel: ''
        cp ${configOf kernel} "$out/${name}.config"
        sha256sum ${kernel}/bzImage >> "$out/kernels.sha256"
      '') variants
    )}
    grep -qx '# CONFIG_IPV6_ILNP is not set' "$out/disabled.config"
    grep -qx 'CONFIG_IPV6_ILNP=y' "$out/enabled.config"
    for variant in disabled enabled; do
      sed '/CONFIG_IPV6_ILNP/d' "$out/$variant.config" | diff -u "$out/stock.config" -
    done
    ${
      if contract then
        ''
          cp ${../../docs/linux-ilnp-testing-implementation-plan.md} "$out/plan.md"
          cp -r ${mode "ipv6" null} "$out/ipv6"
          cp -r ${mode "abi" null} "$out/abi"
          cp -r ${mode "disabled" null} "$out/disabled"
          cp -r ${mode "strict-errors" "12"} "$out/strict-errors"
          cp -r ${mode "c-handover" "12"} "$out/c-handover"
          ${pkgs.python3}/bin/python3 ${reportScripts}/contract.py "$out"
        ''
      else
        ''
          test-handover-vm --mode ipv6 --artifacts "$out/ipv6"
          test-handover-vm --mode ilnp --artifacts "$out/ilnp"
        ''
    }
  ''
