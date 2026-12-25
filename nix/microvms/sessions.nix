# T05 shares the normal C handover and its boot logs with the wire check.
{
  pkgs,
  wire,
  lab,
  handover,
}:
pkgs.runCommand "ilnp-sessions-kvm"
  {
    requiredSystemFeatures = [ "kvm" ];
    nativeBuildInputs = [
      lab
      pkgs.python3
    ];
  }
  ''
    mkdir "$out"
    ln -s ${wire}/{handover,plan.md,kernel.config,kernel.sha256,commits,SHA256SUMS} "$out/"
    test-handover-vm --mode cancel --artifacts "$out/cancel"
    test-handover-vm --mode c-route --nonce 4 --artifacts "$out/route"
    test-handover-vm --mode stress --artifacts "$out/stress-kunit"
    ${handover}/bin/test-handover-vm --mode stress --artifacts "$out/stress-enabled"
    python3 -B ${./.}/sessions.py "$out"
  ''
