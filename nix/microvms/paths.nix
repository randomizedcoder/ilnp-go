# nix/microvms/paths.nix
#
# Two suites from one file. Each collects its cached scenario runs and
# replays their closed captures.
#
#   test-ilnp-paths     path moves and overlap (path_report.py)
#   test-ilnp-delivery  (queued = true) reordering, recovery and delivery
#                       under impairment (delivery_report.py)
{
  pkgs,
  enabled,
  normal,
  trace,
  configOf,
  reportScripts,
  queued ? false,
}:
let
  suite = if queued then "delivery" else "paths";
  inherit (normal) both collect;
  report = if queued then "delivery_report.py" else "path_report.py";
in
pkgs.runCommand "ilnp-${suite}-kvm"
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
    sha256sum ${enabled}/bzImage > "$out/kernels.sha256"
    cp ${configOf enabled} "$out/enabled.config"
    ${
      if queued then
        ''
          ${collect "calibrate" (both [ "T09-T01-go" ])}
          ${collect "reorder" (both [ "MOVE-012-go" ])}
          ${collect "recovery" (both [
            "MOVE-007-go"
            "MOVE-007-c"
            "MOVE-008-go"
            "MOVE-008-c"
            "MOVE-013-go"
          ])}
          ${collect "conditions" (
            both [
              "MOVE-010-go"
              "MOVE-014-go"
            ]
            ++ [
              "MOVE-011-go-4-25ms"
              "MOVE-011-go-12-25ms"
              "MOVE-011-go-4-100ms"
              "MOVE-011-go-12-100ms"
            ]
          )}
        ''
      else
        ''
          ${collect "overlap" (both [
            "MOVE-006-go"
            "MOVE-009-go"
          ])}
          ${collect "paths" (both [
            "MOVE-001-go"
            "MOVE-001-c"
            "MOVE-002-go"
            "MOVE-003-go"
            "MOVE-004-go"
            "MOVE-005-go"
          ])}
        ''
    }
    python3 -B ${reportScripts}/${report} "$out"
  ''
