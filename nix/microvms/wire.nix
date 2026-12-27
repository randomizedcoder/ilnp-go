# nix/microvms/wire.nix
#
# `test-ilnp-wire` (T02): the Go wire tests, the Scapy check and one C
# handover on the KUnit kernel, checked together by wire.py. An explicit
# check on a KVM builder, separate from the host-only flake checks. The
# unit, locators and sessions suites reuse its handover and evidence.
{
  pkgs,
  campaignGoCheck,
  kunitKernel,
  kunit,
  scapy,
  configOf,
}:
let
  inherit (kunit) mode;
  go = campaignGoCheck {
    name = "wire-json";
    script = "go test -json -count=1 . ./ilnpv6";
  };
in
pkgs.runCommand "ilnp-wire-kvm"
  {
    nativeBuildInputs = [ pkgs.python3 ];
  }
  ''
    mkdir "$out"
    cp ${go} "$out/go.jsonl"
    cp ${scapy} "$out/scapy.log"
    cp ${../../docs/linux-ilnp-testing-implementation-plan.md} "$out/plan.md"
    cp ${../../upstream/patches/linux}/{commits,SHA256SUMS} "$out/"
    cp ${configOf kunitKernel} "$out/kernel.config"
    grep -qx 'CONFIG_IPV6_ILNP_KUNIT_TEST=y' "$out/kernel.config"
    sha256sum ${kunitKernel}/bzImage > "$out/kernel.sha256"
    cp -r ${mode "c-handover" "12"} "$out/handover"
    python3 ${./wire.py} "$out"
  ''
