{ pkgs }:
let
  # All builders on one machine bind mount the same read-only store inode.
  # A lock in /tmp would be private to each sandbox. Keep fd 9 open across
  # every boot in a campaign, starting the soak clock only after acquisition.
  shared = builtins.toFile "ilnp-kvm.lock" "ILNP guest lab\n";
  lock = ''
    exec 9<${shared}
    ${pkgs.util-linux}/bin/flock --exclusive 9
  '';
  id = builtins.getEnv "ILNP_RUN_ID";
  stamp =
    if id == "" then
      { }
    else if builtins.match "[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}" id != null then
      { ILNP_RUN_ID = id; }
    else
      throw "Invalid ILNP_RUN_ID (use 1-64 letters, digits, dots, underscores or hyphens starting with a letter or digit)";
in
{
  inherit stamp;
  run =
    name: attrs: script:
    pkgs.runCommand name (attrs // stamp // { requiredSystemFeatures = [ "kvm" ]; }) (lock + script);

  # The direct nix run entry points share the lock with sandboxed builds.
  public =
    runner:
    pkgs.writeShellApplication {
      name = "test-handover-vm";
      text = lock + ''
        exec ${pkgs.lib.getExe runner} "$@"
      '';
    };
}
