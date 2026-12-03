import hashlib
import struct
import unittest
import zlib
from tools.rpv_integrity import inspect_bytes


def fixture(version=4, payload=b"synthetic payload", block=None):
    compressed = zlib.compress(payload)
    body = payload if version == 1 else (block if block is not None else struct.pack("<II", len(compressed), len(payload)) + compressed)
    tail = struct.pack("<QI", 132000000000000000, 1234) + body
    return bytes([version]) + hashlib.md5(tail).digest() + tail


class IntegrityTests(unittest.TestCase):
    def test_v4(self):
        result = inspect_bytes(fixture())
        self.assertEqual(result["version"], 4)
        self.assertEqual(result["duration_ms"], 1234)
        self.assertEqual(result["blocks"], 1)
        self.assertEqual(result["payload_bytes"], 17)

    def test_v1(self):
        self.assertEqual(inspect_bytes(fixture(1))["blocks"], 0)

    def test_v3(self):
        self.assertEqual(inspect_bytes(fixture(3))["version"], 3)

    def test_checksum(self):
        with self.assertRaisesRegex(ValueError, "checksum"):
            inspect_bytes(fixture()[:-1] + b"\x00")

    def test_empty(self):
        with self.assertRaises(ValueError):
            inspect_bytes(b"")

    def test_truncated_block(self):
        with self.assertRaisesRegex(ValueError, "Truncated"):
            inspect_bytes(fixture(block=b"123"))

    def test_expansion_limit(self):
        compressed = zlib.compress(b"A" * 100)
        with self.assertRaisesRegex(ValueError, "length"):
            inspect_bytes(fixture(block=struct.pack("<II", len(compressed), 1) + compressed))

    def test_trailing_zlib_data(self):
        compressed = zlib.compress(b"A") + b"extra"
        with self.assertRaisesRegex(ValueError, "boundary"):
            inspect_bytes(fixture(block=struct.pack("<II", len(compressed), 1) + compressed))


if __name__ == "__main__":
    unittest.main()
