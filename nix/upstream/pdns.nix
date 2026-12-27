# nix/upstream/pdns.nix
#
# PowerDNS Authoritative Server with upstream/patches/pdns: RFC 6742
# additional section processing for the ILNP record types.
#
#   pdnsPatched  the nixpkgs package with the series appended to its own
#                patches. The pin in upstream/pins.json must be the same
#                release, asserted below. Its build runs the PowerDNS
#                unit tests.
#   namedConf    bind backend zone list: testdata/zones/rfc6742.test.zone.
#   check        the integration tests against four servers: patched,
#                patched with the setting off, stock, and patched with
#                the zone signed.
#
# Returns { pdnsPatched, namedConf, check }.
{
  pkgs,
  lib,
  mkGoCheck,
  patchesIn,
  pins,
}:

let
  pdnsPatched =
    assert lib.assertMsg (pins.pdns.version == pkgs.pdns.version)
      "upstream/pins.json pdns version ${pins.pdns.version} differs from the nixpkgs pdns, ${pkgs.pdns.version}";
    pkgs.pdns.overrideAttrs (old: {
      pname = "pdns-ilnp";
      patches = (old.patches or [ ]) ++ patchesIn ../../upstream/patches/pdns;
    });

  namedConf = pkgs.replaceVars ../scripts/pdns-named.conf.in {
    RFC6742_ZONE = ../../testdata/zones/rfc6742.test.zone;
  };

  # --no-shuffle keeps the record order of a reply stable, so a failing
  # test prints the same thing twice.
  serve = ''
    pdns_serve() {
      local package=$1 port=$2 rundir=$3
      shift 3
      mkdir -p "$rundir"
      "$package/bin/pdns_server" --no-config --daemon=no --guardian=no \
        --disable-syslog --loglevel=6 --socket-dir="$rundir" \
        --local-address=127.0.0.1 --local-port="$port" \
        --launch=bind --bind-config=${namedConf} --no-shuffle "$@" \
        > "$rundir/pdns.log" 2>&1 &
      pdns_pids="''${pdns_pids:-} $!"
      for _ in $(seq 100); do
        grep -q 'ready to distribute questions' "$rundir/pdns.log" && return 0
        sleep 0.1
      done
      cat "$rundir/pdns.log"
      return 1
    }
  '';
in
{
  inherit pdnsPatched namedConf;

  # The stock server is the control: it must add nothing, which is what
  # docs/ilnp-dns-additional-section-conflict.md reports for it.
  check = mkGoCheck {
    name = "test-pdns-ilnp";
    script = ''
      ${serve}
      trap 'kill $pdns_pids 2>/dev/null || true' EXIT
      rundir=$(mktemp -d)
      pdns_serve ${pdnsPatched} 15354 $rundir/patched
      pdns_serve ${pdnsPatched} 15355 $rundir/off --ilnp-additional-processing=no
      pdns_serve ${pkgs.pdns} 15356 $rundir/stock

      # The bind backend keeps DNSSEC keys in a database beside the zone
      # file and signs each reply as it is sent.
      mkdir -p $rundir/signed
      printf 'launch=bind\nbind-config=%s\nbind-dnssec-db=%s\n' \
        ${namedConf} $rundir/signed/dnssec.db > $rundir/signed/pdns.conf
      ${pdnsPatched}/bin/pdnsutil --config-dir=$rundir/signed create-bind-db $rundir/signed/dnssec.db
      ${pdnsPatched}/bin/pdnsutil --config-dir=$rundir/signed zone secure rfc6742.test
      pdns_serve ${pdnsPatched} 15357 $rundir/signed --bind-dnssec-db=$rundir/signed/dnssec.db

      run() {
        echo "=== $1: additional section processing $3"
        ILNP_DNS_ADDITIONAL_ADDR=127.0.0.1:$2 ILNP_DNS_ADDITIONAL=$3 ILNP_DNS_ADDITIONAL_SIGNED=''${4:-} \
          go test -tags integration -run IntegrationAdditional -count=1 -v ./resolver
      }
      run "patched PowerDNS" 15354 rfc6742
      run "patched PowerDNS, ilnp-additional-processing=no" 15355 none
      run "stock PowerDNS ${pkgs.pdns.version}" 15356 none
      run "patched PowerDNS, signed zone" 15357 rfc6742 1
    '';
  };
}
