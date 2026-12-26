# Keep each sanitizer boot independent so a failed lab can be retried alone.
{
  pkgs,
  debugBuilds,
  trace,
}:
let
  collect =
    kind: build:
    let
      inherit
        (import ./matrix.nix {
          inherit pkgs;
          handover = build.runner;
        })
        mode
        variant
        ;
    in
    ''
      cp ${build.kernel.dev}/lib/modules/7.4.0/build/.config "$out/${kind}.config"
      sha256sum ${build.kernel}/bzImage >> "$out/kernels.sha256"
      root="$out/${kind}"
      mkdir "$root"
      cp -r ${mode "stress" null} "$root/stress"
      cp -r ${mode "tcp" null} "$root/tcp"
      ${pkgs.lib.concatMapStringsSep "\n"
        (size: ''
          cp -r ${mode "c-handover" size} "$root/c-${size}"
          ${pkgs.lib.concatMapStringsSep "\n"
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
    ${pkgs.lib.concatStringsSep "\n" (pkgs.lib.mapAttrsToList collect debugBuilds)}
    ln -s ${trace}/bin/ilnp-trace "$out/ilnp-trace"
    python3 -B ${./.}/debug_report.py "$out" > "$out/debug.json"
  ''
