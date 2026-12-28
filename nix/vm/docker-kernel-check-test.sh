# nix/vm/docker-kernel-check-test.sh
#
# Table test for `ilnp-docker-kernel-check` (./docker-kernel-check.sh).
# Each row gives a stand-in for moby's check-config.sh, as the text it
# prints and the status it ends with, and what the check must make of it:
#
#   row <ID and description> <stand-in status> <expected status> <expected text> <stand-in output>
#
# The expected text must appear in what the check prints. A stand-in
# status of `absent` means: no such script.

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

failures=0
rows=0

row() {
  local description=$1 standin_status=$2 expected_status=$3 expected_text=$4 report=$5
  local standin=$work/check-config.sh status=0 said
  rows=$((rows + 1))
  rm -f "$standin"
  if [[ $standin_status != absent ]]; then
    printf '%s' "$report" >"$work/report"
    printf 'cat %q\nexit %d\n' "$work/report" "$standin_status" >"$standin"
  fi
  said=$(ilnp-docker-kernel-check "$standin" 2>&1) || status=$?
  if [[ $status -eq $expected_status ]] && grep -qF -- "$expected_text" <<<"$said"; then
    echo "PASS $description"
    return
  fi
  failures=$((failures + 1))
  echo "FAIL $description"
  echo "  expected status $expected_status and the text '$expected_text'"
  echo "  got status $status and:"
  echo "    ${said//$'\n'/$'\n'    }"
}

# What check-config.sh prints, in pieces. Its lines are `name: verdict`.
head='info: reading kernel config from /proc/config.gz ...

Generally Necessary:
- cgroup hierarchy: cgroupv2
  Controllers:
  - cpu: available
  - memory: available
- CONFIG_NAMESPACES: enabled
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
good=$head$bridge$optional$storage$limits

row "KCHK-001 Positive: every required feature is present, the script ends with 0" \
  0 0 "ok (3 kernel options, check-config.sh status 0)" "$good"

row "KCHK-002 Positive: a required feature is a module, as on arm64" \
  0 0 "ok (3 kernel options" "$head- CONFIG_BRIDGE: enabled (as module)
$optional$storage$limits"

row "KCHK-003 Positive: a limit is too low, so the script ends with 1, and nothing required is missing" \
  1 0 "ok (3 kernel options, check-config.sh status 1)" "$head$bridge$optional$storage
Limits:
- /proc/sys/kernel/keys/root_maxkeys: 200
    This should be set to at least 10000

"

row "KCHK-004 Positive: the low limit of KCHK-003 is shown" \
  1 0 "root_maxkeys: 200" "$head$bridge$optional$storage
Limits:
- /proc/sys/kernel/keys/root_maxkeys: 200

"

row "KCHK-005 Positive: an optional feature is missing, which the script does not count" \
  0 0 "ok (3 kernel options" "$head$bridge
Optional Features:
- CONFIG_USER_NS: missing
$storage$limits"

row "KCHK-006 Positive: apparmor is on and its tools are there" \
  0 0 "ok (3 kernel options" "$head- apparmor: enabled and tools installed
$bridge$optional$storage$limits"

row "KCHK-007 Positive: colour codes around the verdicts" \
  0 0 "ok (3 kernel options" "$head- $(printf '\033[37mCONFIG_BRIDGE\033[m: \033[32menabled\033[m')
$optional$storage$limits"

row "KCHK-010 Negative: a required feature is missing, the script ends with 1" \
  1 1 "FAIL (the kernel lacks something Docker needs: - CONFIG_BRIDGE: missing)" "$head- CONFIG_BRIDGE: missing
$optional$storage$limits"

row "KCHK-011 Negative: the section is printed before the failure of KCHK-010" \
  1 1 "- CONFIG_VETH: enabled" "$head- CONFIG_BRIDGE: missing
$optional$storage$limits"

row "KCHK-012 Negative: a required feature is missing and the script still ends with 0" \
  0 1 "- CONFIG_BRIDGE: missing" "$head- CONFIG_BRIDGE: missing
$optional$storage$limits"

row "KCHK-013 Negative: two required features are missing, both are named" \
  1 1 "- CONFIG_BRIDGE: missing; - CONFIG_KEYS: missing" "$head- CONFIG_BRIDGE: missing
- CONFIG_KEYS: missing
$optional$storage$limits"

row "KCHK-014 Negative: cgroup v1, which the script accepts and this check does not" \
  0 1 "- cgroup hierarchy: properly mounted [/sys/fs/cgroup]" "info: reading kernel config from /proc/config.gz ...

Generally Necessary:
- cgroup hierarchy: properly mounted [/sys/fs/cgroup]
- CONFIG_NAMESPACES: enabled
$bridge$optional$storage$limits"

row "KCHK-015 Negative: a cgroup controller is missing, which the script does not count" \
  0 1 "- memory: missing" "info: reading kernel config from /proc/config.gz ...

Generally Necessary:
- cgroup hierarchy: cgroupv2
  Controllers:
  - cpu: available
  - memory: missing
- CONFIG_NAMESPACES: enabled
$bridge$optional$storage$limits"

row "KCHK-016 Negative: apparmor is on without its tools" \
  1 1 "- apparmor: enabled, but apparmor_parser missing" "$head- apparmor: enabled, but apparmor_parser missing
    (look for an \"apparmor\" package for your distribution)
$bridge$optional$storage$limits"

row "KCHK-020 Boundary: the script finds no kernel configuration and prints no section" \
  1 1 "FAIL (check-config.sh printed no 'Generally Necessary' section, and ended with status 1)" \
  "warning: /proc/config.gz does not exist, searching other paths for kernel config ...
error: cannot find kernel config
"

row "KCHK-021 Boundary: what the script said is shown when there is no section" \
  1 1 "error: cannot find kernel config" \
  "warning: /proc/config.gz does not exist, searching other paths for kernel config ...
error: cannot find kernel config
"

row "KCHK-022 Boundary: the script prints nothing and ends with 0" \
  0 1 "printed no 'Generally Necessary' section, and ended with status 0" ""

row "KCHK-023 Boundary: the script stops inside the section, every line so far is good" \
  1 1 "FAIL (the 'Generally Necessary' section is cut short" "$head"

row "KCHK-024 Boundary: the section holds its heading and nothing else" \
  0 1 "FAIL (no cgroup v2 hierarchy)" "Generally Necessary:
$optional$storage$limits"

row "KCHK-025 Boundary: a cgroup line and no kernel option" \
  0 1 "FAIL (no kernel option in the 'Generally Necessary' section)" "Generally Necessary:
- cgroup hierarchy: cgroupv2
$optional$storage$limits"

row "KCHK-026 Boundary: one kernel option is enough for the count" \
  0 0 "ok (1 kernel options" "Generally Necessary:
- cgroup hierarchy: cgroupv2
- CONFIG_VETH: enabled
$optional$storage$limits"

row "KCHK-030 Corner: 'missing' only outside the section, in the storage drivers" \
  0 0 "ok (3 kernel options" "$head$bridge$optional- Storage Drivers:
  - \"btrfs\":
    - CONFIG_BTRFS_FS: missing
$limits"

row "KCHK-031 Corner: a verdict this check does not know is refused" \
  0 1 "- CONFIG_BRIDGE: enabled (built in twice??)" "$head- CONFIG_BRIDGE: enabled (built in twice??)
$optional$storage$limits"

row "KCHK-032 Corner: a line that only starts like a good one" \
  0 1 "- CONFIG_BRIDGE: enabled, but not usable" "$head- CONFIG_BRIDGE: enabled, but not usable
$optional$storage$limits"

row "KCHK-033 Corner: there is no such script" \
  absent 1 "printed no 'Generally Necessary' section, and ended with status 127" ""

row "KCHK-034 Corner: a second section further down, with a missing option, is not ignored" \
  0 1 "- CONFIG_BRIDGE: missing" "$good
Generally Necessary:
- CONFIG_BRIDGE: missing
"

usage_status=0
# No input: a check that did not notice the missing argument would wait
# for a script on its standard input.
usage=$(ilnp-docker-kernel-check 2>&1 </dev/null) || usage_status=$?
rows=$((rows + 1))
if [[ $usage_status -eq 2 && $usage == "usage: ilnp-docker-kernel-check"* ]]; then
  echo "PASS KCHK-040 Boundary: no argument: status 2 and the usage line"
else
  failures=$((failures + 1))
  echo "FAIL KCHK-040 Boundary: no argument: status 2 and the usage line"
  echo "  got status $usage_status and: $usage"
fi

echo "$rows rows, $failures failed"
[[ $failures -eq 0 ]]
