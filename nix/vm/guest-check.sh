# nix/vm/guest-check.sh
#
# `ilnp-guest-check <name> <verdict> <limit> <runner> [argument...]`: boot
# a guest that checks itself, and say whether it passed.
#
# Runs the runner with its output, the guest's console, passed on. The
# guest passed only if both hold:
#
#   - the console has the text <verdict>. The runner's exit status alone
#     says nothing about what ran inside the guest;
#   - the runner ended by itself, with status 0, within <limit> (a
#     duration as timeout(1) reads one: 90m). A guest that reports and
#     then hangs, or whose runner fails, did not run to its end.
#
# <name> starts the line this command prints itself. Exit status 0 for a
# pass, 1 if not, 2 for a call it cannot use. ./guest-check-test.sh has
# the cases.

if (($# < 4)) || [[ -z $2 ]]; then
  echo "usage: ilnp-guest-check <name> <verdict> <limit> <runner> [argument...]" >&2
  exit 2
fi
name=$1 verdict=$2 limit=$3
shift 3

log=$(mktemp)
trap 'rm -f "$log"' EXIT

# --foreground: the guest still owns the terminal. A runner that ignores
# the stop is killed 30 seconds later. `--`: the limit is a limit,
# whatever it looks like.
ended=0
timeout --foreground --kill-after=30 -- "$limit" "$@" | tee "$log" || ended=${PIPESTATUS[0]}

reported=false
said="the guest did not report '$verdict'"
if grep -qF -- "$verdict" "$log"; then
  reported=true
  said="the guest reported '$verdict'"
fi

case $ended in
  0)
    if $reported; then
      exit 0
    fi
    ;;
  124) said+=", and had to be stopped: no end within $limit" ;;
  137) said+=", and its runner was killed" ;;
  *) said+=", and its runner ended with status $ended" ;;
esac
echo "$name: FAIL ($said)" >&2
exit 1
