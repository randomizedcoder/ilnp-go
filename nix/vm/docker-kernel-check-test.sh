# nix/vm/docker-kernel-check-test.sh
#
# Table test for `ilnp-docker-kernel-check` (./docker-kernel-check.sh).
# Each row gives a stand-in for moby's check-config.sh, as the text it
# prints and the status it ends with, and what the check must make of it:
#
#   row <ID and description> <stand-in status> <expected status> \
#     <expected on stdout> <expected on stderr> <stand-in stdout> [<stand-in stderr>]
#
# An expected text must appear on that stream. An empty one means: nothing
# on that stream. A stand-in status of `absent` means: no such script.

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

failures=0
rows=0

# expect <stream> <expected> <got>: empty for empty, else the text in it.
expect() {
  if [[ -z $2 ]]; then
    [[ -z $3 ]] || echo "  expected nothing on $1"
  else
    [[ $3 == *"$2"* ]] || echo "  expected on $1: '$2'"
  fi
}

# verdict <description> <expected status> <expected stdout> <expected stderr> <command>...
verdict() {
  local description=$1 expected_status=$2 expected_out=$3 expected_err=$4
  local status=0 out err wrong
  shift 4
  rows=$((rows + 1))
  out=$("$@" 2>"$work/stderr" </dev/null) || status=$?
  err=$(<"$work/stderr")
  wrong=$(
    [[ $status -eq $expected_status ]] || echo "  expected status $expected_status"
    expect stdout "$expected_out" "$out"
    expect stderr "$expected_err" "$err"
  )
  if [[ -z $wrong ]]; then
    echo "PASS $description"
    return
  fi
  failures=$((failures + 1))
  echo "FAIL $description"
  echo "$wrong"
  echo "  got status $status, on stdout:"
  echo "    ${out//$'\n'/$'\n'    }"
  echo "  on stderr:"
  echo "    ${err//$'\n'/$'\n'    }"
}

row() {
  local description=$1 standin_status=$2 expected_status=$3 expected_out=$4 expected_err=$5
  local standin=$work/check-config.sh
  rm -f "$standin"
  if [[ $standin_status != absent ]]; then
    printf '%s' "$6" >"$work/report"
    printf '%s' "${7-}" >"$work/complaint"
    printf 'cat %q\ncat %q >&2\nexit %d\n' "$work/report" "$work/complaint" "$standin_status" >"$standin"
  fi
  verdict "$description" "$expected_status" "$expected_out" "$expected_err" \
    ilnp-docker-kernel-check "$standin"
}

lacks='FAIL (the kernel lacks something Docker needs:'

# What check-config.sh prints, in pieces. Its lines are `name: verdict`.
intro='info: reading kernel config from /proc/config.gz ...

'
cgroups='Generally Necessary:
- cgroup hierarchy: cgroupv2
  Controllers:
  - cpu: available
  - memory: available
'
head="$intro$cgroups"'- CONFIG_NAMESPACES: enabled
- CONFIG_VETH: enabled
'
bridge='- CONFIG_BRIDGE: enabled
'
optional='
Optional Features:
- CONFIG_USER_NS: enabled
- CONFIG_SECCOMP: enabled
'
storage='- Storage Drivers:
  - "overlay":
    - CONFIG_OVERLAY_FS: enabled
'
limits='
Limits:
- /proc/sys/kernel/keys/root_maxkeys: 1000000

'
low_limit='
Limits:
- /proc/sys/kernel/keys/root_maxkeys: 200
    This should be set to at least 10000

'
no_config='warning: /proc/config.gz does not exist, searching other paths for kernel config ...
error: cannot find kernel config
'
good=$head$bridge$optional$storage$limits

row "KCHK-001 Positive: every required feature is present, the script ends with 0" \
  0 0 "ok (3 kernel options, check-config.sh status 0)" "" "$good"

row "KCHK-002 Positive: a required feature is a module, as on arm64" \
  0 0 "ok (3 kernel options" "" "$head- CONFIG_BRIDGE: enabled (as module)
$optional$storage$limits"

row "KCHK-003 Positive: a limit is too low, so the script ends with 1, and nothing required is missing" \
  1 0 "ok (3 kernel options, check-config.sh status 1)" "" "$head$bridge$optional$storage$low_limit"

row "KCHK-004 Positive: the low limit of KCHK-003 is shown" \
  1 0 "This should be set to at least 10000" "" "$head$bridge$optional$storage$low_limit"

row "KCHK-005 Positive: an optional feature is missing, which the script does not count" \
  0 0 "ok (3 kernel options" "" "$head$bridge
Optional Features:
- CONFIG_USER_NS: missing
$storage$limits"

row "KCHK-006 Positive: apparmor is on and its tools are there" \
  0 0 "ok (3 kernel options" "" "$head- apparmor: enabled and tools installed
$bridge$optional$storage$limits"

row "KCHK-007 Positive: colour codes around the verdicts" \
  0 0 "ok (3 kernel options" "" "$head- $(printf '\033[37mCONFIG_BRIDGE\033[m: \033[32menabled\033[m')
$optional$storage$limits"

row "KCHK-008 Positive: a colour code with two numbers, as the script writes a bad verdict's name" \
  0 0 "ok (3 kernel options" "" "$head- $(printf '\033[1;37mCONFIG_BRIDGE\033[m: \033[1;32menabled\033[m')
$optional$storage$limits"

row "KCHK-009 Positive: the limits are shown under their heading" \
  1 0 "Limits:
- /proc/sys/kernel/keys/root_maxkeys: 200" "" "$head$bridge$optional$storage$low_limit"

row "KCHK-010 Negative: a required feature is missing, the script ends with 1" \
  1 1 "- CONFIG_VETH: enabled" "$lacks - CONFIG_BRIDGE: missing)" "$head- CONFIG_BRIDGE: missing
$optional$storage$limits"

row "KCHK-011 Negative: the failure of KCHK-010 does not claim a pass" \
  1 1 "- CONFIG_BRIDGE: missing" "ilnp-docker-kernel-check: FAIL (" "$head- CONFIG_BRIDGE: missing
$optional$storage$limits"

row "KCHK-012 Negative: a required feature is missing and the script still ends with 0" \
  0 1 "- CONFIG_BRIDGE: missing" "$lacks - CONFIG_BRIDGE: missing)" "$head- CONFIG_BRIDGE: missing
$optional$storage$limits"

row "KCHK-013 Negative: two required features are missing, both are named" \
  1 1 "- CONFIG_KEYS: missing" "$lacks - CONFIG_BRIDGE: missing; - CONFIG_KEYS: missing)" "$head- CONFIG_BRIDGE: missing
- CONFIG_KEYS: missing
$optional$storage$limits"

row "KCHK-014 Negative: cgroup v1, which the script accepts and this check does not" \
  0 1 "- CONFIG_NAMESPACES: enabled" "$lacks - cgroup hierarchy: properly mounted [/sys/fs/cgroup])" "${intro}Generally Necessary:
- cgroup hierarchy: properly mounted [/sys/fs/cgroup]
- CONFIG_NAMESPACES: enabled
$bridge$optional$storage$limits"

row "KCHK-015 Negative: a cgroup controller is missing, which the script does not count" \
  0 1 "- cpu: available" "$lacks - memory: missing)" "${intro}Generally Necessary:
- cgroup hierarchy: cgroupv2
  Controllers:
  - cpu: available
  - memory: missing
- CONFIG_NAMESPACES: enabled
$bridge$optional$storage$limits"

row "KCHK-016 Negative: apparmor is on without its tools" \
  1 1 "- CONFIG_VETH: enabled" \
  "$lacks - apparmor: enabled, but apparmor_parser missing; (look for an \"apparmor\" package for your distribution))" \
  "$head- apparmor: enabled, but apparmor_parser missing
    (look for an \"apparmor\" package for your distribution)
$bridge$optional$storage$limits"

row "KCHK-017 Negative: cgroup v2 with no list of controllers, which the script does not count" \
  0 1 "- cgroup hierarchy: cgroupv2" "$lacks /sys/fs/cgroup/cgroup.controllers: nonexistent??)" "${intro}Generally Necessary:
- cgroup hierarchy: cgroupv2
  Controllers:
  /sys/fs/cgroup/cgroup.controllers: nonexistent??
- CONFIG_NAMESPACES: enabled
$bridge$optional$storage$limits"

row "KCHK-018 Negative: no cgroup hierarchy at all" \
  1 1 "- CONFIG_VETH: enabled" "$lacks - cgroup hierarchy: nonexistent??; (see https://github.com/tianon/cgroupfs-mount))" "${intro}Generally Necessary:
- cgroup hierarchy: nonexistent??
    (see https://github.com/tianon/cgroupfs-mount)
- CONFIG_NAMESPACES: enabled
- CONFIG_VETH: enabled
$bridge$optional$storage$limits"

row "KCHK-020 Boundary: the script finds no kernel configuration and prints no section" \
  1 1 "" "FAIL (check-config.sh printed no 'Generally Necessary' section, and ended with status 1)" \
  "" "$no_config"

row "KCHK-021 Boundary: what the script said is shown when there is no section" \
  1 1 "" "error: cannot find kernel config" "" "$no_config"

row "KCHK-022 Boundary: the script prints nothing and ends with 0" \
  0 1 "" "printed no 'Generally Necessary' section, and ended with status 0" ""

row "KCHK-023 Boundary: the script stops inside the section, every line so far is good" \
  1 1 "- CONFIG_VETH: enabled" "FAIL (the 'Generally Necessary' section is cut short" "$head"

row "KCHK-024 Boundary: the section holds its heading and nothing else" \
  0 1 "Generally Necessary:" "FAIL (no cgroup v2 hierarchy)" "Generally Necessary:
$optional$storage$limits"

row "KCHK-025 Boundary: a cgroup line and no kernel option" \
  0 1 "- cgroup hierarchy: cgroupv2" "FAIL (no kernel option in the 'Generally Necessary' section)" "Generally Necessary:
- cgroup hierarchy: cgroupv2
$optional$storage$limits"

row "KCHK-026 Boundary: one kernel option is enough for the count" \
  0 0 "ok (1 kernel options" "" "Generally Necessary:
- cgroup hierarchy: cgroupv2
- CONFIG_VETH: enabled
$optional$storage$limits"

row "KCHK-027 Boundary: status 2 is not one of the script's verdicts, with a report that reads well" \
  2 1 "- CONFIG_BRIDGE: enabled" "FAIL (check-config.sh ended with status 2." "$good"

row "KCHK-028 Boundary: the script was killed after a report that reads well" \
  137 1 "- CONFIG_BRIDGE: enabled" "FAIL (check-config.sh ended with status 137." "$good"

row "KCHK-030 Corner: 'missing' only outside the section, in the storage drivers" \
  0 0 "ok (3 kernel options" "" "$head$bridge$optional- Storage Drivers:
  - \"btrfs\":
    - CONFIG_BTRFS_FS: missing
$limits"

row "KCHK-031 Corner: a verdict this check does not know is refused" \
  0 1 "- CONFIG_VETH: enabled" "$lacks - CONFIG_BRIDGE: enabled (built in twice??))" "$head- CONFIG_BRIDGE: enabled (built in twice??)
$optional$storage$limits"

row "KCHK-032 Corner: a line that only starts like a good one" \
  0 1 "- CONFIG_VETH: enabled" "$lacks - CONFIG_BRIDGE: enabled, but not usable)" "$head- CONFIG_BRIDGE: enabled, but not usable
$optional$storage$limits"

row "KCHK-033 Corner: there is no such script" \
  absent 1 "" "printed no 'Generally Necessary' section, and ended with status 127" ""

row "KCHK-034 Corner: a second section further down, with a missing option, is not ignored" \
  0 1 "- CONFIG_VETH: enabled" "$lacks - CONFIG_BRIDGE: missing)" "$good
Generally Necessary:
- CONFIG_BRIDGE: missing
"

row "KCHK-035 Corner: a blank line inside the section does not end it" \
  1 1 "- CONFIG_VETH: enabled" "$lacks - CONFIG_BRIDGE: missing)" "$head
- CONFIG_BRIDGE: missing
$optional$storage$limits"

row "KCHK-036 Corner: no blank line before the next heading: the section still ends there" \
  0 0 "ok (3 kernel options" "" "$head${bridge}Optional Features:
- CONFIG_USER_NS: missing
$storage$limits"

# A stand-in that reports a good kernel only for the configuration file it
# is given: the second argument must reach it.
cat >"$work/wants-config.sh" <<FORWARD
[ "\${1-}" = "$work/kernel.config" ] || { echo "error: no kernel config given" >&2; exit 1; }
cat $(printf '%q' "$work/good")
FORWARD
printf '%s' "$good" >"$work/good"

verdict "KCHK-040 Boundary: no argument: status 2 and the usage line" \
  2 "" "usage: ilnp-docker-kernel-check <check-config.sh> [kernel config]" \
  ilnp-docker-kernel-check

verdict "KCHK-041 Positive: the kernel configuration named after the script is passed on to it" \
  0 "ok (3 kernel options, check-config.sh status 0)" "" \
  ilnp-docker-kernel-check "$work/wants-config.sh" "$work/kernel.config"

verdict "KCHK-042 Negative: the stand-in of KCHK-041 without that argument" \
  1 "" "error: no kernel config given" \
  ilnp-docker-kernel-check "$work/wants-config.sh"

# The script complains on stderr while it prints the section.
cat >"$work/complains.sh" <<COMPLAINS
printf '%s' $(printf '%q' "$head")
echo 'grep: /proc/config.gz: binary file matches' >&2
printf '%s' $(printf '%q' "$bridge$optional$storage$limits")
COMPLAINS

verdict "KCHK-037 Corner: the script complains on stderr inside the section" \
  1 "- CONFIG_VETH: enabled" "$lacks grep: /proc/config.gz: binary file matches)" \
  ilnp-docker-kernel-check "$work/complains.sh"

# A script whose name starts with a dash is still a script, not an option
# for the shell that runs it.
printf 'cat %q\n' "$work/good" >"$work/-c"

verdict "KCHK-043 Corner: a script named -c is run, not read as an option" \
  0 "ok (3 kernel options" "" \
  env --chdir="$work" ilnp-docker-kernel-check -c 'echo the argument was run as a command'

echo "$rows rows, $failures failed"
[[ $failures -eq 0 ]]
