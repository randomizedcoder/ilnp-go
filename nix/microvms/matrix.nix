# One build per live lab. Keep replay code and plan text out of its inputs.
{ pkgs, handover }:
let
  inherit (pkgs) lib;
  run =
    name: args:
    pkgs.runCommand "ilnp-${name}"
      {
        requiredSystemFeatures = [ "kvm" ];
        nativeBuildInputs = [ handover ];
      }
      ''
        test-handover-vm ${lib.escapeShellArgs args} --artifacts "$out"
      '';
  mode =
    name: nonce:
    run name (
      [
        "--mode"
        name
      ]
      ++ lib.optionals (nonce != null) [
        "--nonce"
        nonce
      ]
    );
  variant =
    name:
    run name [
      "--variant"
      name
    ];
  both =
    prefixes:
    lib.concatMap (prefix: [
      "${prefix}-4"
      "${prefix}-12"
    ]) prefixes;
  # Keep the same directory layout as --mode for the offline verifiers.
  collect = group: names: ''
    mkdir -p "$out/${group}"
    ${lib.concatMapStringsSep "\n" (name: ''
      cp -r ${variant name} "$out/${group}/${name}"
    '') names}
  '';
in
{
  inherit
    mode
    variant
    both
    collect
    ;
}
