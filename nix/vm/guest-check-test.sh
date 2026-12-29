# nix/vm/guest-check-test.sh
#
# Table test for `ilnp-guest-check` (./guest-check.sh). Each row gives a
# stand-in for the runner of a guest, as a shell script, and what the
# check must make of it:
#
#   row <ID and description> <limit> <expected status> \
#     <expected on stdout> <expected on stderr> <stand-in script> [<argument>...]
#
# An expected text must appear on that stream. An empty one means: nothing
# on that stream. The check is always asked for the verdict in `$verdict`.
# ./table-test.sh, put in front of this file, has `verdict` and `finish`.

name=guest-vm-check
verdict='guest.check: PASS'

row() {
  local description=$1 limit=$2 expected_status=$3 expected_out=$4 expected_err=$5
  shift 5
  printf '%s\n' "$1" >"$work/runner.sh"
  shift
  verdict "$description" "$expected_status" "$expected_out" "$expected_err" \
    ilnp-guest-check "$name" "$verdict" "$limit" bash "$work/runner.sh" "$@"
}

# The lines of the check's own, on stderr.
silent="$name: FAIL (the guest did not report '$verdict')"
stopped="$name: FAIL (the guest reported '$verdict', and had to be stopped: no end within"
hung="$name: FAIL (the guest did not report '$verdict', and had to be stopped: no end within"

# A guest that reports and ends: the one way to pass.

row "GCHK-001 Positive: the verdict, then an end with status 0" \
  1m 0 "$verdict" "" \
  "echo booting; echo '$verdict'; echo 'reboot: Power down'"

row "GCHK-002 Boundary: the verdict is the last text, with no end of line" \
  1m 0 "$verdict" "" \
  "printf '%s' '$verdict'"

row "GCHK-003 Boundary: the verdict inside a console line, with a time stamp and a carriage return" \
  1m 0 "$verdict" "" \
  "printf '[   12.345678] %s\r\n' '$verdict'"

row "GCHK-004 Boundary: an end well inside the limit, after a wait" \
  30s 0 "$verdict" "" \
  "echo '$verdict'; sleep 0.2"

row "GCHK-005 Corner: the arguments after the runner reach it" \
  1m 0 "$verdict" "" \
  "echo \"\$1: \$2\"" guest.check PASS

printf '%s\n' "printf '%s\\n' '--check: PASS'" >"$work/dash.sh"

verdict "GCHK-006 Corner: a verdict that starts with a dash is text, not an option" \
  0 "--check: PASS" "" \
  ilnp-guest-check "$name" "--check: PASS" 1m bash "$work/dash.sh"

# A guest that does not report.

row "GCHK-010 Negative: the check in the guest fails, and the guest ends with status 0" \
  1m 1 "guest.check: FAIL" "$silent" \
  "echo 'guest.check: FAIL (a case failed)'"

row "GCHK-011 Negative: no output at all" \
  1m 1 "" "$silent" \
  "true"

row "GCHK-012 Negative: the verdict of another check" \
  1m 1 "other.check: PASS" "$silent" \
  "echo 'other.check: PASS'"

row "GCHK-013 Boundary: the verdict is read as text, not as a pattern: its dot is a dot" \
  1m 1 "guestXcheck: PASS" "$silent" \
  "echo 'guestXcheck: PASS'"

row "GCHK-014 Boundary: the verdict cut short" \
  1m 1 "guest.check: PAS" "$silent" \
  "printf '%s' 'guest.check: PAS'"

row "GCHK-015 Corner: the verdict on stderr only, which is not the guest's console" \
  1m 1 "" "$silent" \
  "echo '$verdict' >&2"

# A guest that reports and does not end as it should. The verdict alone
# is not a pass.

row "GCHK-020 Negative: the verdict, then no end within the limit" \
  1s 1 "$verdict" "$stopped 1s)" \
  "echo '$verdict'; exec sleep 60"

row "GCHK-021 Negative: no verdict and no end within the limit" \
  1s 1 "booting" "$hung 1s)" \
  "echo booting; exec sleep 60"

row "GCHK-022 Negative: the verdict, then the runner ends with status 1" \
  1m 1 "$verdict" "$name: FAIL (the guest reported '$verdict', and its runner ended with status 1)" \
  "echo '$verdict'; exit 1"

row "GCHK-023 Boundary: the verdict, then the runner ends with status 255" \
  1m 1 "$verdict" "and its runner ended with status 255)" \
  "echo '$verdict'; exit 255"

row "GCHK-024 Corner: the verdict, then the runner is killed" \
  1m 1 "$verdict" "$name: FAIL (the guest reported '$verdict', and its runner was killed)" \
  "echo '$verdict'; kill -KILL \$\$"

row "GCHK-025 Corner: the verdict, then the runner ends with the status of a time limit of its own" \
  1m 1 "$verdict" "$stopped 1m)" \
  "echo '$verdict'; exit 124"

row "GCHK-026 Negative: no verdict, and the runner ends with status 3" \
  1m 1 "" "$name: FAIL (the guest did not report '$verdict', and its runner ended with status 3)" \
  "exit 3"

row "GCHK-027 Corner: a runner that ignores the stop is killed 30 seconds after it" \
  1s 1 "$verdict" "$name: FAIL (the guest reported '$verdict', and its runner was killed)" \
  "trap '' TERM; echo '$verdict'; exec sleep 120"

# The call itself.

verdict "GCHK-030 Negative: a runner that does not exist" \
  1 "" "$name: FAIL (the guest did not report '$verdict', and its runner ended with status 127)" \
  ilnp-guest-check "$name" "$verdict" 1m "$work/no-such-runner"

verdict "GCHK-031 Negative: a limit that is not a duration" \
  1 "" "$name: FAIL (the guest did not report '$verdict', and its runner ended with status 125)" \
  ilnp-guest-check "$name" "$verdict" soon true

verdict "GCHK-035 Corner: a limit that starts with a dash is a limit, not an option of timeout" \
  1 "" "$name: FAIL (the guest did not report '$verdict', and its runner ended with status 125)" \
  ilnp-guest-check "$name" "$verdict" --help true

usage='usage: ilnp-guest-check <name> <verdict> <limit> <runner> [argument...]'

verdict "GCHK-032 Boundary: no runner: status 2 and the usage line" \
  2 "" "$usage" \
  ilnp-guest-check "$name" "$verdict" 1m

verdict "GCHK-033 Boundary: no argument: status 2 and the usage line" \
  2 "" "$usage" \
  ilnp-guest-check

verdict "GCHK-034 Negative: an empty verdict, which every console would have" \
  2 "" "$usage" \
  ilnp-guest-check "$name" "" 1m echo anything

# The console is kept in a file while the guest runs. Nothing of it stays.
mkdir "$work/tmp"
printf '%s\n' "echo '$verdict'" >"$work/runner.sh"

verdict "GCHK-040 Corner: a pass leaves no file behind" \
  0 "$verdict" "" \
  env TMPDIR="$work/tmp" ilnp-guest-check "$name" "$verdict" 1m bash "$work/runner.sh"

verdict "GCHK-041 Corner: the temporary directory of GCHK-040 is empty" \
  0 "" "" \
  find "$work/tmp" -mindepth 1

printf '%s\n' "echo '$verdict'; exec sleep 60" >"$work/runner.sh"

verdict "GCHK-042 Corner: a stopped guest leaves no file behind" \
  1 "$verdict" "$stopped 1s)" \
  env TMPDIR="$work/tmp" ilnp-guest-check "$name" "$verdict" 1s bash "$work/runner.sh"

verdict "GCHK-043 Corner: the temporary directory of GCHK-042 is empty" \
  0 "" "" \
  find "$work/tmp" -mindepth 1

finish
