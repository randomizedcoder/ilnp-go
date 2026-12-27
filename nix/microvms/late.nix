# Reproduce F018 with a server echo held until after the first LU ACK.
{
  pkgs,
  handover,
  live,
}:
let
  run =
    nonce:
    live.run "ilnp-late-echo-go-${nonce}" { nativeBuildInputs = [ handover ]; } ''
      test-handover-vm --variant MOVE-001-go-${nonce} --late-echo --artifacts "$out"
    '';
in
pkgs.runCommand "ilnp-late-echo-kvm" { nativeBuildInputs = [ pkgs.jq ]; } ''
  mkdir -p "$out"
  cp -r ${run "4"} "$out/go-4"
  cp -r ${run "12"} "$out/go-12"
  for nonce in 4 12; do
    jq -e '.pass and .verdict == "pass" and .late_echo.held >= 1' \
      "$out/go-$nonce/result.json" > /dev/null
  done
''
