# nix/vm/docker-check.sh
#
# `ilnp-docker-check`, run inside the `ilnp-docker-vm` guest. ./docker.nix
# wraps it with writeShellApplication and sets:
#
#   ILNP_IMAGE    the loaded test image, name:tag
#   CHECK_CONFIG  moby's contrib/check-config.sh
#
# It checks the kernel and the daemon, then the cases DDNS-090 to DDNS-096
# of docs/docker-ilnp-dns-design.md: connections between two containers,
# `client` and `server`, where the client finds the server by its name in
# Docker's DNS. An asserted case ends the run on its first failure. An
# observed case only prints what happened.

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

fail() {
  echo "ilnp-docker-check: FAIL ($*)" >&2
  exit 1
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
  zcat /proc/config.gz | grep -x 'CONFIG_IPV6_ILNP=y'

  # The kernel, as moby judges it: nothing under "Generally Necessary"
  # may be missing. The script's exit status also counts its optional
  # features, so read the section.
  local necessary
  necessary=$(bash "$CHECK_CONFIG" 2>&1 | sed 's/\x1b\[[0-9;]*m//g' |
    sed -n '/^Generally Necessary:/,/^$/p')
  echo "$necessary"
  if grep -q 'missing' <<<"$necessary"; then
    fail "the kernel lacks something Docker needs"
  fi
  grep -q 'cgroup hierarchy: cgroupv2' <<<"$necessary" || fail "no cgroup v2 hierarchy"

  docker version --format 'daemon {{.Server.Version}}, client {{.Client.Version}}'
  docker info --format 'storage {{.Driver}}, cgroup {{.CgroupDriver}} v{{.CgroupVersion}}, kernel {{.KernelVersion}}'
  docker image inspect --format 'image {{index .RepoTags 0}}' "$ILNP_IMAGE"

  # A container from the loaded image, on the guest's kernel.
  local kernel
  kernel=$(docker run --rm --network none "$ILNP_IMAGE" uname -r)
  [[ $kernel == "$(uname -r)" ]] || fail "the container reports kernel '$kernel'"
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

# pair <network> <prefix>: fresh containers `server` and `client`.
pair() {
  docker rm --force server client > /dev/null 2>&1 || true
  start server "$1" "$2:$nid"
  start client "$1"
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

# capture <label>: record what reaches the server's eth0, ICMPv6 apart.
# A filter on TCP would miss a segment behind a destination option.
capture() {
  local tries=0
  inside server tcpdump -ni eth0 -l -v 'ip6 and not icmp6' \
    > "$work/$1.packets" 2> "$work/$1.tcpdump" &
  capture_pid=$!
  until grep -q 'listening on' "$work/$1.tcpdump"; do
    tries=$((tries + 1))
    if ((tries > 100)); then
      fail "$1: tcpdump did not start"
    fi
    sleep 0.1
  done
}

captured() {
  sleep 1
  kill "$capture_pid" 2> /dev/null || true
  wait "$capture_pid" 2> /dev/null || true
}

# syns <label>: the SYN segments captured, and those behind a destination
# option, which is where the Nonce is.
syns() {
  local all nonce
  all=$(grep -c 'Flags \[S\],' "$work/$1.packets" || true)
  nonce=$(grep -c 'DSTOPT.*Flags \[S\],' "$work/$1.packets" || true)
  echo "$all $nonce"
}

# serve <label> <address> <size> <probe flag>...: a probe server in the
# container `server`, waiting for one connection.
serve() {
  local label=$1 address=$2 size=$3 tries=0
  shift 3
  docker exec server timeout 60 ilnp-probe "$@" server "$address" "$size" "$port" \
    > "$work/$label.server.out" 2> "$work/$label.server.err" &
  server_pid=$!
  until grep -qx listening "$work/$label.server.out"; do
    tries=$((tries + 1))
    if ((tries > 100)); then
      cat "$work/$label.server.err" >&2
      fail "$label: the server did not listen"
    fi
    sleep 0.1
  done
}

# listen: an ordinary TCP listener in the container `server`, one that
# knows nothing of ILNP.
listen() {
  local tries=0
  docker exec --detach server sh -c "while true; do nc -l -p $port; done" > /dev/null
  until [[ -n $(inside server ss -H -ltn "sport = :$port") ]]; do
    tries=$((tries + 1))
    if ((tries > 100)); then
      fail "the ordinary listener did not start"
    fi
    sleep 0.1
  done
}

# dial <label> <address> <size> <probe flag>...: the probe client in the
# container `client`. It asks Docker's DNS, as /etc/resolv.conf names it,
# for `server`. On an ILNP session it has one marker echoed and closes.
# Returns the client's status.
dial() {
  local label=$1 address=$2 size=$3
  shift 3
  printf '%s\nclose %s\n' "$marker" "$closing" |
    timeout 60 docker exec --interactive client ilnp-probe "$@" -dns system -name server \
      client "$address" "$size" "$port" \
      > "$work/$label.client.out" 2> "$work/$label.client.err"
}

# session <label> <network> <prefix> <size> <offload> <probe flag>...: a
# probe server and a probe client in fresh containers. Sets `status`, the
# client's.
session() {
  local label=$1 network=$2 prefix=$3 size=$4 where=$5
  shift 5
  pair "$network" "$prefix"
  offload "$where"
  capture "$label"
  serve "$label" "$prefix:$nid" "$size" "$@"
  status=0
  dial "$label" "$prefix:$nid" "$size" "$@" || status=$?
  captured
  if ((status != 0)); then
    # The server still waits for a connection.
    docker rm --force server > /dev/null
  fi
  wait "$server_pid" 2> /dev/null || true
}

# established <label> <prefix> <size>: require an ILNP session, as each end
# reports it. The probe prints `connected` only after IPV6_ILNP_INFO shows
# a negotiated session, and logs a `frame=` line only after that check.
#
# The server's exit status is not used. It checks once more after the
# echo of the closing frame, by when the client's FIN may have arrived,
# and the kernel reports a session only while the socket is established.
established() {
  local label=$1 address="$2:$nid" size=$3 said nonce
  said=$(tr '\n' ' ' < "$work/$label.client.out")
  if ((status != 0)) || [[ $said != "connected $marker closed 2 " ]]; then
    cat "$work/$label.client.err" >&2
    fail "$label: the client ended with status $status and said '$said'"
  fi
  grep -Eq "frame=0 .*nonce_size=$size .*peer=$address( |\$)" "$work/$label.client.err" ||
    fail "$label: the client reports no session with $address"
  grep -Eq "frame=1 .*nonce_size=$size local=$address " "$work/$label.server.err" ||
    fail "$label: the server reports no session"
  read -r _ nonce < <(syns "$label")
  ((nonce >= 1)) || fail "$label: no SYN with a destination option reached the server"
}

# outcome <label>: one line on how a client ended.
outcome() {
  local said last
  said=$(tr '\n' ' ' < "$work/$1.client.out")
  last=$(tail -n 1 "$work/$1.client.err" | sed 's/^[0-9:.]* //')
  echo "status $status, said '${said% }', last log line '$last'"
}

# DDNS-090 and DDNS-091: a strict connection by name, with no fallback,
# through ilnpnet and through the socket options.
by_name() {
  local case=$1 size=$2
  session "$case-ilnpnet" ilnpa "$ilnp_prefix" "$size" both -ilnpnet
  established "$case-ilnpnet" "$ilnp_prefix" "$size"
  session "$case-sockopt" ilnpa "$ilnp_prefix" "$size" both
  established "$case-sockopt" "$ilnp_prefix" "$size"
  echo "$case: PASS ($size-byte nonce: negotiated on both ends, marker echoed, with ilnpnet and with the socket options)"
}

# DDNS-092: the same client on a network without the option. The server is
# as able as before. Only the records are missing.
no_records() {
  local all
  session DDNS-092 plain "$plain_prefix" 4 both -ilnpnet
  ((status != 0)) || fail "DDNS-092: the client connected on a network without the option"
  grep -q 'not an ILNPv6 host' "$work/DDNS-092.client.err" ||
    fail "DDNS-092: $(outcome DDNS-092)"
  read -r all _ < <(syns DDNS-092)
  ((all == 0)) || fail "DDNS-092: $all SYN segments reached the server"
  echo "DDNS-092: PASS (no records on a network without the option: 'not an ILNPv6 host', and no SYN sent)"
}

# DDNS-093: a strict client to a listener that has not opted in, on an
# ILNP network. Docker publishes records for every container there.
plain_listener() {
  local all nonce
  pair ilnpa "$ilnp_prefix"
  offload both
  listen
  capture DDNS-093
  status=0
  dial DDNS-093 "$ilnp_prefix:$nid" 4 -ilnpnet || status=$?
  captured
  if ((status == 0)) || grep -q connected "$work/DDNS-093.client.out"; then
    fail "DDNS-093: a strict client connected to an ordinary listener"
  fi
  read -r all nonce < <(syns DDNS-093)
  # The listener is there: an ordinary client reaches it.
  docker exec client nc -w 5 "$ilnp_prefix:$nid" "$port" < /dev/null ||
    fail "DDNS-093: the ordinary listener does not answer an ordinary client either"
  echo "DDNS-093: PASS (strict client refused by an ordinary listener: $(outcome DDNS-093). $nonce of $all SYN segments carried a destination option. An ordinary client connects)"
}

# DDNS-095: DDNS-092 with a fallback dialer.
fallback() {
  local said
  pair plain "$plain_prefix"
  offload both
  listen
  status=0
  dial DDNS-095 "$plain_prefix:$nid" 4 -ilnpnet -fallback || status=$?
  said=$(tr '\n' ' ' < "$work/DDNS-095.client.out")
  if ((status != 0)) || [[ $said != "ordinary [$plain_prefix:$nid]:$port " ]]; then
    cat "$work/DDNS-095.client.err" >&2
    fail "DDNS-095: $(outcome DDNS-095)"
  fi
  echo "DDNS-095: PASS (with a fallback dialer: an ordinary IPv6 connection to the address in the AAAA record)"
}

# DDNS-094: DDNS-090 with checksum offload left on, at one end or both.
# DDNS-090 itself has it off in both containers and nowhere else.
offload_observed() {
  local where
  for where in none client server; do
    session "DDNS-094-$where" ilnpa "$ilnp_prefix" 4 "$where" -ilnpnet
    echo "DDNS-094: observed, tx off at '$where': $(outcome "DDNS-094-$where"). SYN segments at the server: $(syns "DDNS-094-$where" | cut -d' ' -f1)"
  done
}

# tracked: packets that Docker's rule for known connections has matched on
# the bridges. A packet that connection tracking calls invalid never
# matches it.
tracked() {
  ip6tables -L DOCKER-CT -n -v -x | awk '/ESTABLISHED/ { n += $1 } END { print n + 0 }'
}

# DDNS-096: DDNS-090 with connection tracking validating checksums, which
# is the default, and not.
conntrack_observed() {
  local value before
  for value in 1 0; do
    sysctl -qw "net.netfilter.nf_conntrack_checksum=$value"
    conntrack_checksum=$value
    before=$(tracked)
    session "DDNS-096-$value" ilnpa "$ilnp_prefix" 4 both -ilnpnet
    echo "DDNS-096: observed, nf_conntrack_checksum=$value in the guest and both containers: $(outcome "DDNS-096-$value"). Packets matched as an established connection on the bridge: $(($(tracked) - before))"
  done
  sysctl -qw net.netfilter.nf_conntrack_checksum=1
  conntrack_checksum=
}

environment

docker network create --ipv6 --subnet "$ilnp_prefix::/64" \
  --opt com.docker.network.ilnp=true ilnpa > /dev/null
docker network create --ipv6 --subnet "$plain_prefix::/64" plain > /dev/null
docker network inspect --format 'network {{.Name}}: {{range .IPAM.Config}}{{.Subnet}} {{end}}options {{.Options}}' ilnpa plain

pair ilnpa "$ilnp_prefix"
echo "DNS, as a container on ilnpa sees it ($(docker exec client grep nameserver /etc/resolv.conf)):"
docker exec client ilnp-lookup server | sed 's/^/  /'

by_name DDNS-090 4
by_name DDNS-091 12
no_records
plain_listener
fallback
offload_observed
conntrack_observed

docker rm --force server client > /dev/null 2>&1 || true
echo "ilnp-docker-check: PASS (DDNS-090 to 093 and 095 asserted, DDNS-094 and 096 observed)"
