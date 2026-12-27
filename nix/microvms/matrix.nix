# One build per live lab. Keep replay code and plan text out of its inputs.
{ pkgs, handover }:
let
  inherit (pkgs) lib;
  live = import ./live.nix { inherit pkgs; };
  run =
    name: args:
    live.run "ilnp-${name}"
      {
        nativeBuildInputs = [ handover ];
      }
      ''
        test-handover-vm ${lib.escapeShellArgs args} --artifacts "$out"
      '';
  mode =
    name: nonce:
    let
      kernel =
        if name == "ipv6" || name == "cancel" then
          "stock"
        else if name == "disabled" then
          "disabled"
        else
          handover.ilnpKernel;
      suffix = lib.optionalString (nonce != null) "-${nonce}";
    in
    run "${kernel}-${name}${suffix}" (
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
    run "${handover.ilnpKernel}-${name}" [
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
