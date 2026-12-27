# nix/microvms/debug.nix
#
# `test-ilnp-debug`: stress, TCP, C handovers and two recovery scenarios
# on the KASAN and KCSAN kernels. Each sanitizer boot is a run of its own,
# so a failed lab can be retried alone.
{
  pkgs,
  lib,
  debugBuilds,
  matrixFor,
  trace,
  configOf,
  reportScripts,
}:
let
  collect =
    kind: build:
    let
      inherit (matrixFor build.runner) mode variant;
    in
    ''
      cp ${configOf build.kernel} "$out/${kind}.config"
      sha256sum ${build.kernel}/bzImage >> "$out/kernels.sha256"
      root="$out/${kind}"
      mkdir "$root"
      cp -r ${mode "stress" null} "$root/stress"
      cp -r ${mode "tcp" null} "$root/tcp"
      ${lib.concatMapStringsSep "\n"
        (size: ''
          cp -r ${mode "c-handover" size} "$root/c-${size}"
          ${lib.concatMapStringsSep "\n"
            (case: ''
              cp -r ${variant "${case}-go-${size}"} "$root/${case}-${size}"
              cp "$root/${case}-${size}/scenario.json" "$root/${case}-${size}.json"
            '')
            [
              "MOVE-007"
              "MOVE-008"
            ]
          }
        '')
        [
          "4"
          "12"
        ]
      }
    '';
in
pkgs.runCommand "ilnp-debug-kvm"
  {
    nativeBuildInputs = [
      pkgs.python3
      trace
    ];
  }
  ''
    mkdir "$out"
    cp ${../../docs/linux-ilnp-testing-implementation-plan.md} "$out/plan.md"
    cp ${../../upstream/patches/linux}/{commits,SHA256SUMS} "$out/"
    ${lib.concatStringsSep "\n" (lib.mapAttrsToList collect debugBuilds)}
    ln -s ${trace}/bin/ilnp-trace "$out/ilnp-trace"
    python3 -B ${reportScripts}/debug_report.py "$out" > "$out/debug.json"
  ''
