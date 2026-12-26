# Run one path suite serially and replay the closed captures.
{
  pkgs,
  enabled,
  handover,
  trace,
  queued ? false,
}:
let
  suite = if queued then "delivery" else "paths";
  modes = if queued then "calibrate reorder recovery conditions" else "overlap paths";
  report = if queued then "delivery_report.py" else "path_report.py";
in
pkgs.runCommand "ilnp-${suite}-kvm"
  {
    requiredSystemFeatures = [ "kvm" ];
    nativeBuildInputs = [
      handover
      pkgs.python3
      trace
    ];
  }
  ''
    mkdir "$out"
    cp ${../../docs/linux-ilnp-testing-implementation-plan.md} "$out/plan.md"
    cp ${../../upstream/patches/linux}/{commits,SHA256SUMS} "$out/"
    sha256sum ${enabled}/bzImage > "$out/kernels.sha256"
    cp ${enabled.dev}/lib/modules/7.4.0/build/.config "$out/enabled.config"
    for mode in ${modes}; do
      test-handover-vm --mode "$mode" --artifacts "$out/$mode"
    done
    python3 -B ${./.}/${report} "$out"
  ''
