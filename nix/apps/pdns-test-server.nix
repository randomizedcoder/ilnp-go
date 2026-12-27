# nix/apps/pdns-test-server.nix
#
# `nix run path:.#pdns-test-server`: the patched PowerDNS (nix/upstream/pdns.nix)
# in the foreground, serving rfc6742.test. as it was when the flake was
# evaluated. LISTEN overrides the address (ADDR:PORT). Extra
# arguments go to pdns_server, e.g. --ilnp-additional-processing=no.
{ pkgs, upstream }:

pkgs.writeShellApplication {
  name = "pdns-test-server";
  runtimeInputs = [ pkgs.coreutils ];
  text = ''
    listen=''${LISTEN:-127.0.0.1:5354}
    rundir=$(mktemp -d)
    trap 'rm -rf "$rundir"' EXIT
    echo "pdns-test-server: rfc6742.test. on $listen (Ctrl-C to stop)"
    ${upstream.pdnsPatched}/bin/pdns_server --no-config --daemon=no --guardian=no \
      --disable-syslog --loglevel=4 --socket-dir="$rundir" \
      --local-address="''${listen%:*}" --local-port="''${listen##*:}" \
      --launch=bind --bind-config=${upstream.pdnsNamedConf} "$@" || true
  '';
}
