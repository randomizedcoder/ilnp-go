# Keep each T06 guest run cacheable independently of the report.
{
  pkgs,
  enabled,
  kunitKernel,
  handover,
  lab,
}:
let
  normal = import ./matrix.nix { inherit pkgs handover; };
  kunit = import ./matrix.nix {
    inherit pkgs;
    handover = lab;
  };
  inherit (normal) both;
in
pkgs.runCommand "ilnp-tcp-kvm"
  {
    nativeBuildInputs = [ pkgs.python3 ];
  }
  ''
    mkdir "$out"
    cp ${../../docs/linux-ilnp-testing-implementation-plan.md} "$out/plan.md"
    cp ${../../upstream/patches/linux}/{commits,SHA256SUMS} "$out/"
    sha256sum ${enabled}/bzImage ${kunitKernel}/bzImage > "$out/kernels.sha256"
    cp ${enabled.dev}/lib/modules/7.4.0/build/.config "$out/enabled.config"
    cp ${kunitKernel.dev}/lib/modules/7.4.0/build/.config "$out/kunit.config"
    cp -r ${normal.mode "tcp" null} "$out/enabled"
    cp -r ${kunit.mode "tcp" null} "$out/kunit"
    ${normal.collect "mtu" (both [
      "MTU-003-go"
      "MTU-004-1279-go"
      "MTU-004-1280-go"
      "MTU-004-1281-go"
    ])}
    ${normal.collect "streams" (both [
      "TCP-001-c"
      "TCP-005-go"
    ])}
    ${kunit.collect "shared" (both [
      "MULTI-001-go"
      "MULTI-002-go"
      "MULTI-003-go"
      "MULTI-004-4-go"
      "MULTI-004-8-go"
      "MULTI-004-16-go"
    ])}
    python3 -B ${./.}/tcp_report.py "$out"
  ''
