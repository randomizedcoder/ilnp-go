# nix/vm/docker-check.sh
#
# `ilnp-docker-check`, run inside the `ilnp-docker-vm` guest. ./docker.nix
# wraps it with writeShellApplication and sets:
#
#   ILNP_IMAGE    the loaded test image, name:tag
#   CHECK_CONFIG  moby's contrib/check-config.sh, read by `ilnp-docker-kernel-check`
#
# It checks the kernel and the daemon, then the cases DDNS-090 to DDNS-096
# of docs/docker-ilnp-dns-design.md: connections between two containers,
# `client` and `server`, where the client finds the server by its name in
# Docker's DNS. An asserted case ends the run on its first failure, and
# shows what that case recorded. An observed case only prints what
# happened.
#
# It leaves the guest as it found it, so it can run again: its containers
# and networks are removed, on a pass and on a failure.

: "${ILNP_IMAGE:?is set by the wrapper in ./docker.nix}"
: "${CHECK_CONFIG:?is set by the wrapper in ./docker.nix}"

work=$(mktemp -d)
# The case in hand: its files in $work are named <label>.<what>.
label=
capture_pid=
server_pid=
# The guest's nf_conntrack_checksum, while DDNS-096 has changed it.
checksum_before=

# stop <pid>: end a background command of this script, if there is one.
stop() {
  if [[ -n $1 ]]; then
    kill "$1" 2> /dev/null || true
    wait "$1" 2> /dev/null || true
  fi
}

# clear_lab: no container and no network of this check.
clear_lab() {
  docker rm --force server client > /dev/null 2>&1 || true
  docker network rm ilnpa plain > /dev/null 2>&1 || true
}

cleanup() {
  stop "$capture_pid"
  stop "$server_pid"
  clear_lab
  if [[ -n $checksum_before ]]; then
    sysctl -qw "net.netfilter.nf_conntrack_checksum=$checksum_before" || true
  fi
  rm -rf "$work"
}
trap cleanup EXIT

# fail <reason>: show what the case in hand recorded, then end the run.
fail() {
  local file
  for file in "$work/$label".*; do
    if [[ -n $label && -s $file ]]; then
      echo "--- ${file##*/}, its last lines:" >&2
      tail -n 30 "$file" >&2
    fi
  done
  echo "ilnp-docker-check: FAIL ($*)" >&2
  exit 1
}

# await <reason to fail> <command>...: the command succeeds within ten
# seconds.
await() {
  local reason=$1 tries=0
  shift
  until "$@"; do
    tries=$((tries + 1))
    if ((tries > 100)); then
      fail "$reason"
    fi
    sleep 0.1
  done
}

# The server is the same node on each network: one Node Identifier, with
# the network's /64 as its Locator.
nid=14:4fff:ff20:ee64
ilnp_prefix=2001:db8:1140:a000
plain_prefix=2001:db8:1140:b000
port=9002
marker=11112222333344445555666677778888
closing=8888777766665555444433332222aaaa
# Set to 0 or 1 to give new containers that nf_conntrack_checksum.
conntrack_checksum=

environment() {
  uname -srm
  local config
  config=$(zcat /proc/config.gz)
  grep -x 'CONFIG_IPV6_ILNP=y' <<< "$config"

  # The kernel, as moby judges it: ./docker-kernel-check.sh.
  ilnp-docker-kernel-check "$CHECK_CONFIG" || fail "the kernel is not what Docker needs"

  docker version --format 'daemon {{.Server.Version}}, client {{.Client.Version}}'
  docker info --format 'storage {{.Driver}}, cgroup {{.CgroupDriver}} v{{.CgroupVersion}}, kernel {{.KernelVersion}}'
  docker image inspect --format 'image {{index .RepoTags 0}}' "$ILNP_IMAGE"

  # A container from the loaded image, on the guest's kernel.
  local kernel here
  kernel=$(docker run --rm --network none "$ILNP_IMAGE" uname -r)
  here=$(uname -r)
  [[ $kernel == "$here" ]] || fail "the container reports kernel '$kernel'"
  echo "container: kernel $kernel"
}

# inside <container> <command>...: run a command of the guest in the
# container's network namespace. It stands for what a container with
# NET_ADMIN and the tool would run itself.
inside() {
  local pid
  pid=$(docker inspect --format '{{.State.Pid}}' "$1")
  shift
  nsenter --target "$pid" --net "$@"
}

# start <name> <network> [<IPv6 address>]: a container that sleeps, with
# the two TCP settings the handover lab also clears.
start() {
  local fixed=()
  if [[ -n ${3-} ]]; then
    fixed=(--ip6 "$3")
  fi
  docker run --detach --name "$1" --network "$2" "${fixed[@]}" \
    --sysctl net.ipv4.tcp_syncookies=0 --sysctl net.ipv4.tcp_fastopen=0 \
    "$ILNP_IMAGE" > /dev/null
  if [[ -n $conntrack_checksum ]]; then
    inside "$1" sysctl -qw "net.netfilter.nf_conntrack_checksum=$conntrack_checksum"
  fi
}

# pair <label> <network> <prefix>: fresh containers `server` and `client`
# for the case <label>.
pair() {
  label=$1
  docker rm --force server client > /dev/null 2>&1 || true
  start server "$2" "$3:$nid"
  start client "$2"
}

# offload <where>: turn transmit checksum offload off on eth0. An ILNP
# checksum leaves the Locators out, which no device computes.
#   none    nowhere: Docker as it comes
#   client, server, both
offload() {
  local c
  for c in client server; do
    if [[ $1 == "$c" || $1 == both ]]; then
      inside "$c" ethtool -K eth0 tx off > /dev/null
    fi
  done
}

# capture: record what reaches the server's eth0, ICMPv6 apart. A filter
# on TCP would miss a segment behind a destination option.
capture() {
  inside server tcpdump -ni eth0 -l -v 'ip6 and not icmp6' \
    > "$work/$label.packets" 2> "$work/$label.tcpdump" &
  capture_pid=$!
  await "$label: tcpdump did not start" grep -q 'listening on' "$work/$label.tcpdump"
}

captured() {
  sleep 1
  stop "$capture_pid"
  capture_pid=
}

# syns: count the SYN segments captured, as `syn_all`, and those behind a
# destination option, which is where the Nonce is, as `syn_nonce`.
syns() {
  syn_all=$(grep -c 'Flags \[S\],' "$work/$label.packets" || true)
  syn_nonce=$(grep -c 'DSTOPT.*Flags \[S\],' "$work/$label.packets" || true)
}

# serve <address> <size> <probe flag>...: a probe server in the container
# `server`, waiting for one connection.
serve() {
  local address=$1 size=$2
  shift 2
  docker exec server timeout 60 ilnp-probe "$@" server "$address" "$size" "$port" \
    > "$work/$label.server.out" 2> "$work/$label.server.err" &
  server_pid=$!
  await "$label: the server did not listen" grep -qx listening "$work/$label.server.out"
}

listening() {
  local sockets
  sockets=$(inside server ss -H -ltn "sport = :$port")
  [[ -n $sockets ]]
}

# listen: an ordinary TCP listener in the container `server`, one that
# knows nothing of ILNP.
listen() {
  docker exec --detach server sh -c "while true; do nc -l -p $port; done" > /dev/null
  await "$label: the ordinary listener did not start" listening
}

# dial <address> <size> <probe flag>...: the probe client in the container
# `client`. It asks Docker's DNS, as /etc/resolv.conf names it, for
# `server`. On an ILNP session it has one marker echoed and closes.
# Returns the client's status.
dial() {
  local address=$1 size=$2
  shift 2
  printf '%s\nclose %s\n' "$marker" "$closing" |
    timeout 60 docker exec --interactive client ilnp-probe "$@" -dns system -name server \
      client "$address" "$size" "$port" \
      > "$work/$label.client.out" 2> "$work/$label.client.err"
}

# said: what the client printed, on one line.
said() {
  tr '\n' ' ' < "$work/$label.client.out"
}

# session <label> <network> <prefix> <size> <offload> <probe flag>...: a
# probe server and a probe client in fresh containers. Sets `status`, the
# client's.
session() {
  local network=$2 prefix=$3 size=$4 where=$5
  pair "$1" "$network" "$prefix"
  shift 5
  offload "$where"
  capture
  serve "$prefix:$nid" "$size" "$@"
  status=0
  dial "$prefix:$nid" "$size" "$@" || status=$?
  captured
  if ((status != 0)); then
    # The server still waits for a connection.
    docker rm --force server > /dev/null
  fi
  wait "$server_pid" 2> /dev/null || true
  server_pid=
}

# established <prefix> <size>: require an ILNP session, as each end
# reports it. The probe prints `connected` only after IPV6_ILNP_INFO shows
# a negotiated session, and logs a `frame=` line only after that check.
#
# The server's exit status is not used. It checks once more after the
# echo of the closing frame, by when the client's FIN may have arrived,
# and the kernel reports a session only while the socket is established.
established() {
  local address="$1:$nid" size=$2 printed
  printed=$(said)
  if ((status != 0)) || [[ $printed != "connected $marker closed 2 " ]]; then
    fail "$label: the client ended with status $status and said '$printed'"
  fi
  grep -Eq "frame=0 .*nonce_size=$size .*peer=$address( |\$)" "$work/$label.client.err" ||
    fail "$label: the client reports no session with $address"
  grep -Eq "frame=1 .*nonce_size=$size local=$address " "$work/$label.server.err" ||
    fail "$label: the server reports no session"
  syns
  ((syn_nonce >= 1)) || fail "$label: no SYN with a destination option reached the server"
}

# outcome: one line on how the client ended.
outcome() {
  local printed last
  printed=$(said)
  last=$(tail -n 1 "$work/$label.client.err")
  # Without the time the log line starts with.
  if [[ $last =~ ^[0-9:.]+\ (.*)$ ]]; then
    last=${BASH_REMATCH[1]}
  fi
  echo "status $status, said '${printed% }', last log line '$last'"
}

# DDNS-090 and DDNS-091: a strict connection by name, with no fallback,
# through ilnpnet and through the socket options.
by_name() {
  local case=$1 size=$2
  session "$case-ilnpnet" ilnpa "$ilnp_prefix" "$size" both -ilnpnet
  established "$ilnp_prefix" "$size"
  session "$case-sockopt" ilnpa "$ilnp_prefix" "$size" both
  established "$ilnp_prefix" "$size"
  echo "$case: PASS ($size-byte nonce: negotiated on both ends, marker echoed, with ilnpnet and with the socket options)"
}

# DDNS-092: the same client on a network without the option. The server is
# as able as before. Only the records are missing.
no_records() {
  local how
  session DDNS-092 plain "$plain_prefix" 4 both -ilnpnet
  ((status != 0)) || fail "DDNS-092: the client connected on a network without the option"
  how=$(outcome)
  grep -q 'not an ILNPv6 host' "$work/DDNS-092.client.err" || fail "DDNS-092: $how"
  syns
  ((syn_all == 0)) || fail "DDNS-092: $syn_all SYN segments reached the server"
  echo "DDNS-092: PASS (no records on a network without the option: 'not an ILNPv6 host', and no SYN sent)"
}

# DDNS-093: a strict client to a listener that has not opted in, on an
# ILNP network. Docker publishes records for every container there, so the
# client finds the server and offers a session: every SYN carries a Nonce.
# No session comes of it, and the client does not settle for less.
plain_listener() {
  local how
  pair DDNS-093 ilnpa "$ilnp_prefix"
  offload both
  listen
  capture
  status=0
  dial "$ilnp_prefix:$nid" 4 -ilnpnet || status=$?
  captured
  how=$(outcome)
  if ((status == 0)) || grep -q connected "$work/DDNS-093.client.out"; then
    fail "DDNS-093: a strict client connected to an ordinary listener: $how"
  fi
  syns
  if ((syn_nonce < 1 || syn_nonce != syn_all)); then
    fail "DDNS-093: the client did not offer a session: $syn_nonce of $syn_all SYN segments carried a destination option. $how"
  fi
  # The listener is there: an ordinary client reaches it.
  docker exec client nc -w 5 "$ilnp_prefix:$nid" "$port" < /dev/null ||
    fail "DDNS-093: the ordinary listener does not answer an ordinary client either"
  echo "DDNS-093: PASS (strict client refused by an ordinary listener: $how. $syn_nonce of $syn_all SYN segments carried a destination option. An ordinary client connects)"
}

# DDNS-095: DDNS-092 with a fallback dialer.
fallback() {
  local printed how
  pair DDNS-095 plain "$plain_prefix"
  offload both
  listen
  status=0
  dial "$plain_prefix:$nid" 4 -ilnpnet -fallback || status=$?
  printed=$(said)
  how=$(outcome)
  if ((status != 0)) || [[ $printed != "ordinary [$plain_prefix:$nid]:$port " ]]; then
    fail "DDNS-095: $how"
  fi
  echo "DDNS-095: PASS (with a fallback dialer: an ordinary IPv6 connection to the address in the AAAA record)"
}

# DDNS-094: DDNS-090 with checksum offload left on, at one end or both.
# DDNS-090 itself has it off in both containers and nowhere else.
offload_observed() {
  local where how
  for where in none client server; do
    session "DDNS-094-$where" ilnpa "$ilnp_prefix" 4 "$where" -ilnpnet
    how=$(outcome)
    syns
    echo "DDNS-094: observed, tx off at '$where': $how. SYN segments at the server: $syn_all"
  done
}

# tracked: packets that Docker's rule for known connections has matched on
# the bridges. A packet that connection tracking calls invalid never
# matches it.
tracked() {
  local rules
  rules=$(ip6tables -L DOCKER-CT -n -v -x)
  awk '/ESTABLISHED/ { n += $1 } END { print n + 0 }' <<< "$rules"
}

# DDNS-096: DDNS-090 with connection tracking validating checksums, which
# is the default, and not.
conntrack_observed() {
  local value before after how
  checksum_before=$(sysctl -n net.netfilter.nf_conntrack_checksum)
  for value in 1 0; do
    sysctl -qw "net.netfilter.nf_conntrack_checksum=$value"
    conntrack_checksum=$value
    before=$(tracked)
    session "DDNS-096-$value" ilnpa "$ilnp_prefix" 4 both -ilnpnet
    after=$(tracked)
    how=$(outcome)
    echo "DDNS-096: observed, nf_conntrack_checksum=$value in the guest and both containers: $how. Packets matched as an established connection on the bridge: $((after - before))"
  done
  sysctl -qw "net.netfilter.nf_conntrack_checksum=$checksum_before"
  checksum_before=
  conntrack_checksum=
}

environment

# What an earlier run left, if it was killed.
clear_lab
docker network create --ipv6 --subnet "$ilnp_prefix::/64" \
  --opt com.docker.network.ilnp=true ilnpa > /dev/null
docker network create --ipv6 --subnet "$plain_prefix::/64" plain > /dev/null
docker network inspect --format 'network {{.Name}}: {{range .IPAM.Config}}{{.Subnet}} {{end}}options {{.Options}}' ilnpa plain

pair lookup ilnpa "$ilnp_prefix"
resolver=$(docker exec client grep nameserver /etc/resolv.conf)
echo "DNS, as a container on ilnpa sees it ($resolver):"
records=$(docker exec client ilnp-lookup server)
echo "  ${records//$'\n'/$'\n'  }"

by_name DDNS-090 4
by_name DDNS-091 12
no_records
plain_listener
fallback
offload_observed
conntrack_observed

echo "ilnp-docker-check: PASS (DDNS-090 to 093 and 095 asserted, DDNS-094 and 096 observed)"
