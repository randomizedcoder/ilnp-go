# nix/vm/table-test.sh
#
# What the table tests of this directory share: it is put in front of
# each of them (./default.nix). A test calls `verdict` for each row, or
# from a `row` of its own, and ends with `finish`.
#
# An expected text must appear on that stream. An empty one means: nothing
# on that stream.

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

# finish: the count of rows, and the status of the whole table.
finish() {
  echo "$rows rows, $failures failed"
  [[ $failures -eq 0 ]]
}
