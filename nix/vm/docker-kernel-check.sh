# nix/vm/docker-kernel-check.sh
#
# `ilnp-docker-kernel-check <check-config.sh> [kernel config]`: the kernel
# as moby judges it. Runs moby's contrib/check-config.sh and reads its
# "Generally Necessary" section: Docker needs every line of it, and this
# check a cgroup v2 hierarchy as well.
#
# The script's exit status does not decide. It is also 1 for a key limit
# that is too low, outside that section, and 0 with a cgroup controller
# missing, inside it. So the section is read line by line, from its
# heading to the next one, and a line passes only with a verdict from the
# list below: wording this check does not know fails it. A status other
# than 0 or 1 is not a verdict of the script at all, and fails.
#
# Prints the section. Exit status 0 if the kernel passes, 1 if not, 2 for
# a call without an argument. ./docker-kernel-check-test.sh has the cases.

if (($# == 0)); then
  echo "usage: ilnp-docker-kernel-check <check-config.sh> [kernel config]" >&2
  exit 2
fi

fail() {
  echo "ilnp-docker-kernel-check: FAIL ($*)" >&2
  exit 1
}

raw=$(mktemp)
trap 'rm -f "$raw"' EXIT

# `--`: the first argument is a script, whatever it looks like.
status=0
bash -- "$@" >"$raw" 2>&1 || status=$?
report=$(sed 's/\x1b\[[0-9;]*m//g' "$raw")

# A heading is a line of words and a colon, from the first column:
# "Generally Necessary:", "Optional Features:", "Limits:".
heading='^[A-Z][A-Za-z ]*:$'
part() {
  awk -v heading="$heading" -v wanted="$1:" '$0 ~ heading { inside = ($0 == wanted) } inside' <<<"$report"
}

section=$(part 'Generally Necessary')
if [[ -z $section ]]; then
  echo "$report" >&2
  fail "check-config.sh printed no 'Generally Necessary' section, and ended with status $status"
fi
echo "$section"

# check-config.sh stops at its first failing command. A section that the
# next heading does not follow may lack its last lines.
if ! grep -qx 'Optional Features:' <<<"$report"; then
  fail "the 'Generally Necessary' section is cut short: check-config.sh ended with status $status before 'Optional Features'"
fi

good='enabled|enabled \(as module\)|available|cgroupv2|enabled and tools installed'
accepted="^(Generally Necessary:|  Controllers:| *- [^:]+: ($good))?\$"
refused=$(grep -Ev "$accepted" <<<"$section" | sed 's/^ *//' | paste -s -d ';' || true)
if [[ -n $refused ]]; then
  fail "the kernel lacks something Docker needs: ${refused//;/; }"
fi

grep -qx -- '- cgroup hierarchy: cgroupv2' <<<"$section" || fail "no cgroup v2 hierarchy"
options=$(grep -c '^- CONFIG_' <<<"$section" || true)
((options > 0)) || fail "no kernel option in the 'Generally Necessary' section"

if ((status > 1)); then
  fail "check-config.sh ended with status $status. Its own verdicts are 0 and 1, so it did not finish"
fi
if ((status != 0)); then
  echo "check-config.sh ended with status $status. Nothing in the section above is the reason. Its limits:"
  part Limits
fi
echo "ilnp-docker-kernel-check: ok ($options kernel options, check-config.sh status $status)"
