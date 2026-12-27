"""Exercise the namespace fixture's socket checks without a guest."""
import socket
import struct
import unittest
from unittest.mock import Mock

import stress


class StressTest(unittest.TestCase):
    def test_original_path(self) -> None:
        a, b, c = (socket.inet_pton(socket.AF_INET6, f"2001:db8:1::{n}") for n in (1, 2, 3))
        for description, nonce, local, peer, peer_nonce, negotiated, accepted in [
            ("short nonces", 4, b, a, 4, 1, True),
            ("long nonces", 12, b, a, 12, 1, True),
            ("local changed", 4, c, a, 4, 1, False),
            ("peer changed", 12, b, c, 12, 1, False),
            ("nonce size changed", 12, b, a, 4, 1, False),
            ("lost negotiation", 4, b, a, 4, 0, False),
        ]:
            with self.subTest(description):
                client, server = Mock(), Mock()
                client.getsockopt.return_value = struct.pack("=II16s16sI", 1, nonce, a, b, nonce)
                server.getsockopt.return_value = struct.pack("=II16s16sI", negotiated, nonce, local, peer, peer_nonce)
                if accepted:
                    stress.check_original_path(client, server, nonce)
                else:
                    with self.assertRaisesRegex(RuntimeError, "original path"):
                        stress.check_original_path(client, server, nonce)
