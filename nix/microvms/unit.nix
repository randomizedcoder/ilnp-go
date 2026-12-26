# T12. Reuse the two KUnit boots and Go wire tests from the C handover.
{
  pkgs,
  mkGoCheck,
  wire,
}:
let
  go = mkGoCheck {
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
    python3 -B ${./.}/unit_report.py "$out" > "$out/unit.json"
  ''
