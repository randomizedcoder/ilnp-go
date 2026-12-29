# nix/vm/self-check.nix
#
# The systemd unit of a guest that checks itself at boot. It runs one
# command with its output on the console, then powers the guest off,
# whether or not the command passed: the caller reads the verdict from
# the console (./default.nix).
#
#   check        the package to run
#   description  the unit's description
#   limit        how long the check may run. After that it has failed
#   after, wants the units to wait for. Not `requires`: if one of them
#                fails, the check must still run, report it and power off
{ lib }:

{
  check,
  description,
  limit,
  after ? [ ],
  wants ? [ ],
}:
{
  inherit description after wants;
  wantedBy = [ "multi-user.target" ];
  serviceConfig = {
    Type = "oneshot";
    ExecStart = lib.getExe check;
    TimeoutStartSec = limit;
    StandardOutput = "journal+console";
    StandardError = "journal+console";
  };
  unitConfig = {
    SuccessAction = "poweroff";
    FailureAction = "poweroff";
  };
}
