# nix/microvms/sessions.nix
#
# `test-ilnp-sessions` (T05): session set-up, cancellation, route changes
# and stress on both kernels. Shares the normal C handover and its boot
# logs with the wire suite.
{
  pkgs,
  wire,
  normal,
  kunit,
  reportScripts,
}:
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
    python3 -B ${reportScripts}/sessions.py "$out"
  ''
