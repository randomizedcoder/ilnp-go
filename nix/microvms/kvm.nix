# Explicit KVM target. Never depend on it from ordinary flake checks.
{
  pkgs,
  handover,
  stock,
  enabled,
  disabled,
  contract ? false,
}:
let
  inherit (import ./matrix.nix { inherit pkgs handover; }) mode;
  live = import ./live.nix { inherit pkgs; };
  run = if contract then pkgs.runCommand else live.run;
  variants = { inherit stock enabled disabled; };
  metadata = pkgs.writeText "ilnp-build.json" (
    builtins.toJSON {
      inherit (builtins.fromJSON (builtins.readFile ../../upstream/pins.json)) linux;
      nixpkgs = (builtins.fromJSON (builtins.readFile ../../flake.lock)).nodes.nixpkgs.locked.rev;
      inherit (pkgs.stdenv.cc) version;
      go = pkgs.go_1_27.version;
      kernels = pkgs.lib.mapAttrs (_: toString) variants;
    }
  );
in
run (if contract then "ilnp-contract-kvm" else "ilnp-handover-kvm")
  (pkgs.lib.optionalAttrs (!contract) {
    nativeBuildInputs = [ handover ];
  })
  ''
    mkdir -p "$out"
    cp ${metadata} "$out/build.json"
    cp -r ${../../upstream/patches/linux} "$out/series"
    ${pkgs.lib.concatStringsSep "\n" (
      pkgs.lib.mapAttrsToList (name: kernel: ''
        cp ${kernel.dev}/lib/modules/7.4.0/build/.config "$out/${name}.config"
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
          ${pkgs.python3}/bin/python3 ${./.}/contract.py "$out"
        ''
      else
        ''
          test-handover-vm --mode ipv6 --artifacts "$out/ipv6"
          test-handover-vm --mode ilnp --artifacts "$out/ilnp"
        ''
    }
  ''
