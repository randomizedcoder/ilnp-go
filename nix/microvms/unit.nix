# nix/microvms/unit.nix
#
# `test-ilnp-unit` (T12): the KUnit results and the Go unit tests. No live
# run of its own: it reuses the two KUnit boots and the Go wire tests of
# the wire suite's C handover.
{
  pkgs,
  campaignGoCheck,
  wire,
  reportScripts,
}:
let
  go = campaignGoCheck {
    name = "trace-client-json";
    script = "go test -json -count=1 ./internal/ilnpwire ./cmd/ilnp-trace ./ilnpnet";
  };
in
pkgs.runCommand "ilnp-unit"
  {
    nativeBuildInputs = [ pkgs.python3 ];
  }
  ''
    mkdir "$out"
    ln -s ${wire}/{handover,plan.md,kernel.config,kernel.sha256,commits,SHA256SUMS} "$out/"
    sha256sum --check "$out/kernel.sha256"
    cat ${wire}/go.jsonl ${go} > "$out/go.jsonl"
    python3 -B ${reportScripts}/unit_report.py "$out" > "$out/unit.json"
  ''
