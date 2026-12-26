# T11. Keep both debug kernels and the serial guest matrix opt-in.
{
  pkgs,
  debugBuilds,
  trace,
}:
pkgs.runCommand "ilnp-debug-kvm"
  {
    requiredSystemFeatures = [ "kvm" ];
    nativeBuildInputs = [
      pkgs.python3
      trace
    ];
  }
  ''
    mkdir "$out"
    cp ${../../docs/linux-ilnp-testing-implementation-plan.md} "$out/plan.md"
    cp ${../../upstream/patches/linux}/{commits,SHA256SUMS} "$out/"
    ${pkgs.lib.concatStringsSep "\n" (
      pkgs.lib.mapAttrsToList (kind: build: ''
        cp ${build.kernel.dev}/lib/modules/7.4.0/build/.config "$out/${kind}.config"
        sha256sum ${build.kernel}/bzImage >> "$out/kernels.sha256"
        python3 -B ${./.}/debug_report.py "$out" --run ${kind} ${build.runner}/bin/test-handover-vm
      '') debugBuilds
    )}
    ln -s ${trace}/bin/ilnp-trace "$out/ilnp-trace"
    python3 -B ${./.}/debug_report.py "$out" > "$out/debug.json"
  ''
