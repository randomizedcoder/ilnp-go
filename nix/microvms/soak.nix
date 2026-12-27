# nix/microvms/soak.nix
#
# `test-ilnp-soak`: one serial, opt-in KVM campaign of up to four hours
# (the timeout includes boot and teardown), then its report, packaged with
# the scripts that replay it.
{
  pkgs,
  lib,
  live,
  enabled,
  handover,
  trace,
  configOf,
}:
let
  # Preserve one monotonic timeline, including teardown between modes.
  campaign =
    live.run "ilnp-soak-campaign"
      {
        nativeBuildInputs = [
          handover
          pkgs.python3
        ];
      }
      ''
        mkdir "$out"
        timeout --kill-after=30s 4h python3 -B ${./soak_run.py} "$out"
      '';
  scripts = lib.fileset.toSource {
    root = ./.;
    fileset = lib.fileset.unions [
      ./conditions.py
      ./contract.py
      ./cycles.py
      ./delivery.py
      ./late_echo.py
      ./path_matrix.py
      ./probe_log.py
      ./recovery.py
      ./routed_mtu.py
      ./runner.py
      ./sessions.py
      ./soak.py
      ./soak_report.py
      ./soak_run.py
      ./tcp_matrix.py
      ./wire.py
    ];
  };
in
pkgs.runCommand "ilnp-soak-kvm"
  {
    nativeBuildInputs = [ pkgs.python3 ];
  }
  ''
    mkdir "$out"
    cd "$out"
    cp ${../../docs/linux-ilnp-testing-implementation-plan.md} plan.md
    cp -r ${../../upstream/patches/linux} series
    (cd series && sha256sum --check SHA256SUMS)
    cp ${configOf enabled} enabled.config
    grep -qx 'CONFIG_IPV6_ILNP=y' enabled.config
    sha256sum ${enabled}/bzImage > kernel.sha256
    ln -s ${trace}/bin/ilnp-trace ilnp-trace
    ln -s ${scripts} replay
    cp -r ${campaign}/. .
    python3 -B replay/soak_report.py "$out" --package
    python3 -B replay/soak_report.py "$out" --verify
  ''
