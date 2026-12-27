# nix/microvms/matrix.nix
#
# One derivation per live lab run, so each run is cached, retried and
# shared between suites on its own. Keep replay code and plan text out of
# a run's inputs: a change to either must not rerun it.
#
# Returns a function from a runner to { mode, variant, both, collect }:
#
#   mode name nonce  the run of `--mode name`, with `--nonce` when not null
#   variant name     the run of the scenario `--variant name`
#   both prefixes    each prefix with the -4 and -12 nonce sizes
#   collect group names  shell that copies those scenario runs to $out/group
{ lib, live }:

handover:
let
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
