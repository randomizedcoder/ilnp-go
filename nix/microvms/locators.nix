# The successful C move already ran in the wire check on this kernel.
{
  pkgs,
  wire,
  lab,
}:
pkgs.runCommand "ilnp-locators-kvm"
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
    test-handover-vm --mode c-timeout --nonce 4 --artifacts "$out/timeout"
    python3 -B ${./.}/locators.py "$out"
  ''
