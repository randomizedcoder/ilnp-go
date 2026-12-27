# The successful C move already ran in the wire check on this kernel.
{
  pkgs,
  wire,
  lab,
}:
let
  inherit
    (import ./matrix.nix {
      inherit pkgs;
      handover = lab;
    })
    mode
    ;
in
pkgs.runCommand "ilnp-locators-kvm"
  {
    nativeBuildInputs = [ pkgs.python3 ];
  }
  ''
    mkdir "$out"
    ln -s ${wire}/{handover,plan.md,kernel.config,kernel.sha256,commits,SHA256SUMS} "$out/"
    cp -r ${mode "c-timeout" "4"} "$out/timeout"
    python3 -B ${./.}/locators.py "$out"
  ''
