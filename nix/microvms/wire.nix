# Explicit T02 check on a KVM builder, separate from host-only flake checks.
{
  pkgs,
  mkGoCheck,
  kernel,
  lab,
  scapy,
}:
let
  inherit
    (import ./matrix.nix {
      inherit pkgs;
      handover = lab;
    })
    mode
    ;
  go = mkGoCheck {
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
    cp ${kernel.dev}/lib/modules/7.4.0/build/.config "$out/kernel.config"
    grep -qx 'CONFIG_IPV6_ILNP_KUNIT_TEST=y' "$out/kernel.config"
    sha256sum ${kernel}/bzImage > "$out/kernel.sha256"
    cp -r ${mode "c-handover" "12"} "$out/handover"
    python3 ${./wire.py} "$out"
  ''
