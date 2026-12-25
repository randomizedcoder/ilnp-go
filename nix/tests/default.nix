# nix/tests/default.nix
#
# Go tests, sandboxed. Every attribute is a `nix flake check` target.
#
{
  pkgs,
  mkGoCheck,
  fuzzCheck,
  knotConf,
  zoneFile,
  ilnpv6Testdata,
}:

let
  versions = import ../versions.nix { inherit pkgs; };
in
{
  test-go-unit = mkGoCheck {
    name = "test-go-unit";
    script = "go test -count=1 -v ./...";
  };

  test-go-race = mkGoCheck {
    name = "test-go-race";
    cgo = true;
    script = "go test -race -count=1 ./...";
  };

  test-fuzz-smoke = fuzzCheck;

  # scapy rebuilds every ilnpv6 wire fixture from its fields and must get
  # the bytes the Go tests read, so checksums and lengths come from an
  # implementation other than the one under test.
  test-ilnpv6-scapy = pkgs.runCommand "ilnp-go-test-ilnpv6-scapy" {
    nativeBuildInputs = [ versions.scapy ];
  } "python3 -I ${ilnpv6Testdata}/scapy_fixtures.py check ${ilnpv6Testdata}/fixtures.txt > $out";

  # knotd serves the fixture zone on loopback inside the sandbox; the
  # `integration`-tagged tests query it. kzonecheck first, so a broken zone
  # fails with the zone error rather than a query timeout.
  test-dns-zone = mkGoCheck {
    name = "test-dns-zone";
    nativeBuildInputs = [ versions.knot ];
    script = ''
      kzonecheck -o ilnp.test. ${zoneFile}
      rundir=$(mktemp -d)
      port=15353
      sed -e "s|@ZONEFILE@|${zoneFile}|" -e "s|@RUNDIR@|$rundir|g" \
        -e "s|@LISTEN@|127.0.0.1@$port|" ${knotConf} > $rundir/knot.conf
      knotd -c $rundir/knot.conf > $rundir/knotd.log 2>&1 &
      knotd_pid=$!
      trap 'kill $knotd_pid 2>/dev/null || true' EXIT
      for _ in $(seq 50); do
        grep -q 'server started answering' $rundir/knotd.log && break
        sleep 0.1
      done
      grep -q 'server started answering' $rundir/knotd.log || { cat $rundir/knotd.log; exit 1; }
      ILNP_DNS_ADDR=127.0.0.1:$port go test -tags integration -run Integration -count=1 -v ./...
    '';
  };
}
