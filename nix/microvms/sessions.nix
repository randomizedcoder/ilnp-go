# T05 shares the normal C handover and its boot logs with the wire check.
{
  pkgs,
  wire,
  lab,
  handover,
}:
let
  normal = import ./matrix.nix { inherit pkgs handover; };
  kunit = import ./matrix.nix {
    inherit pkgs;
    handover = lab;
  };
in
pkgs.runCommand "ilnp-sessions-kvm"
  {
    nativeBuildInputs = [ pkgs.python3 ];
  }
  ''
    mkdir "$out"
    ln -s ${wire}/{handover,plan.md,kernel.config,kernel.sha256,commits,SHA256SUMS} "$out/"
    cp -r ${kunit.mode "cancel" null} "$out/cancel"
    cp -r ${kunit.mode "c-route" "4"} "$out/route"
    cp -r ${kunit.mode "stress" null} "$out/stress-kunit"
    cp -r ${normal.mode "stress" null} "$out/stress-enabled"
    python3 -B ${./.}/sessions.py "$out"
  ''
