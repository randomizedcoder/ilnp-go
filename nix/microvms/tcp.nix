# Serialize the T06 guests to keep unrelated VM load out of the timing checks.
{
  pkgs,
  enabled,
  kunitKernel,
  handover,
  lab,
}:
pkgs.runCommand "ilnp-tcp-kvm"
  {
    requiredSystemFeatures = [ "kvm" ];
    nativeBuildInputs = [ pkgs.python3 ];
  }
  ''
    mkdir "$out"
    cp ${../../docs/linux-ilnp-testing-implementation-plan.md} "$out/plan.md"
    cp ${../../upstream/patches/linux}/{commits,SHA256SUMS} "$out/"
    sha256sum ${enabled}/bzImage ${kunitKernel}/bzImage > "$out/kernels.sha256"
    cp ${enabled.dev}/lib/modules/7.4.0/build/.config "$out/enabled.config"
    cp ${kunitKernel.dev}/lib/modules/7.4.0/build/.config "$out/kunit.config"
    ${handover}/bin/test-handover-vm --mode tcp --artifacts "$out/enabled"
    ${lab}/bin/test-handover-vm --mode tcp --artifacts "$out/kunit"
    ${handover}/bin/test-handover-vm --mode mtu --artifacts "$out/mtu"
    ${handover}/bin/test-handover-vm --mode streams --artifacts "$out/streams"
    ${lab}/bin/test-handover-vm --mode shared --artifacts "$out/shared"
    python3 -B ${./.}/tcp_report.py "$out"
  ''
