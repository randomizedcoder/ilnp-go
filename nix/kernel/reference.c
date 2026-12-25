// Historical endpoint. The patched files NSS module registers the peer
// with the reference kernel during getaddrinfo().
#include <arpa/inet.h>
#include <netdb.h>
#include <netinet/icmp6.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <unistd.h>

static void check(int value, const char *what)
{
	if (value < 0) {
		perror(what);
		exit(1);
	}
}

int main(int argc, char **argv)
{
	struct addrinfo hints = { .ai_family = AF_INET6 };
	struct addrinfo *peer;
	struct timeval timeout = { .tv_sec = 4 };
	char line[128], reply[256];
	int fd, rc, seq = 0;

	if (argc != 2)
		return 2;
	int ping = !strcmp(argv[1], "ping");
	hints.ai_socktype = ping ? SOCK_RAW : SOCK_STREAM;
	hints.ai_protocol = ping ? IPPROTO_ICMPV6 : IPPROTO_TCP;
	rc = getaddrinfo("ilnp-server", NULL, &hints, &peer);
	if (rc) {
		fprintf(stderr, "getaddrinfo: %s\n", gai_strerror(rc));
		return 1;
	}
	fd = socket(AF_INET6, hints.ai_socktype, hints.ai_protocol);
	check(fd, "socket");
	check(setsockopt(fd, SOL_SOCKET, SO_RCVTIMEO, &timeout, sizeof(timeout)), "timeout");
	if (!ping)
		((struct sockaddr_in6 *)peer->ai_addr)->sin6_port = htons(9000);
	check(connect(fd, peer->ai_addr, peer->ai_addrlen), "connect");
	freeaddrinfo(peer);
	setbuf(stdout, NULL);
	puts("ready");
	while (fgets(line, sizeof(line), stdin)) {
		struct icmp6_hdr header = { .icmp6_type = ICMP6_ECHO_REQUEST,
			.icmp6_id = htons(64), .icmp6_seq = htons(++seq) };
		char request[sizeof(header) + sizeof(line)];
		size_t prefix = ping ? sizeof(header) : 0;
		size_t length = prefix + strlen(line);

		memcpy(request, &header, prefix);
		memcpy(request + prefix, line, strlen(line));
		if (send(fd, request, length, 0) != (ssize_t)length)
			return 1;
		rc = recv(fd, reply, ping ? sizeof(reply) : length, ping ? 0 : MSG_WAITALL);
		if (rc != (int)length || memcmp(request + prefix, reply + prefix, length - prefix))
			return 1;
		if (ping && ((unsigned char)reply[0] != ICMP6_ECHO_REPLY ||
			     memcmp(request + 4, reply + 4, 4)))
			return 1;
		fputs(line, stdout);
	}
	return 0;
}
