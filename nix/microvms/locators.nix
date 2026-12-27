# nix/microvms/locators.nix
#
# `test-ilnp-locators`: locator updates, successful and timed out. The
# successful C move already ran in the wire suite on this kernel, so only
# the timeout is a run of its own.
{
  pkgs,
  wire,
  kunit,
  reportScripts,
}:
pkgs.runCommand "ilnp-locators-kvm"
  {
    nativeBuildInputs = [ pkgs.python3 ];
  }
  ''
    mkdir "$out"
    ln -s ${wire}/{handover,plan.md,kernel.config,kernel.sha256,commits,SHA256SUMS} "$out/"
    cp -r ${kunit.mode "c-timeout" "4"} "$out/timeout"
    python3 -B ${reportScripts}/locators.py "$out"
  ''
