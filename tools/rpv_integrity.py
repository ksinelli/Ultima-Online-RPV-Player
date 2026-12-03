"""Read-only Razor Packet Video container integrity inspection (v1–v4)."""
import argparse
import datetime as dt
import hashlib
import json
import struct
import zlib
from pathlib import Path

MAX_FILE = 256 * 1024 * 1024
MAX_RAW = 512 * 1024 * 1024
MAX_BLOCK = 20_000_000


def inspect_bytes(data):
    """Validate structure without exposing recording names, chat, or addresses."""
    if not 29 <= len(data) <= MAX_FILE:
        raise ValueError("Invalid file size")
    version = data[0]
    if version not in (1, 2, 3, 4):
        raise ValueError("Unsupported RPV version")
    if hashlib.md5(data[17:]).digest() != data[1:17]:
        raise ValueError("Embedded checksum mismatch")
    ticks, duration = struct.unpack_from("<QI", data, 17)
    try:
        recorded = dt.datetime(1601, 1, 1, tzinfo=dt.timezone.utc) + dt.timedelta(microseconds=ticks // 10)
    except OverflowError as exc:
        raise ValueError("Invalid recording timestamp") from exc
    offset, total, blocks = 29, 0, 0
    if version == 1:
        total = len(data) - offset
    else:
        while offset < len(data):
            if len(data) - offset < 8:
                raise ValueError("Truncated block header")
            compressed, raw = struct.unpack_from("<II", data, offset)
            offset += 8
            if not (0 < compressed <= len(data) - offset and 0 < raw <= MAX_BLOCK and total + raw <= MAX_RAW):
                raise ValueError("Invalid block size")
            decoder = zlib.decompressobj()
            try:
                decoded = decoder.decompress(data[offset:offset + compressed], raw + 1)
            except zlib.error as exc:
                raise ValueError("Invalid compressed block") from exc
            if len(decoded) != raw or not decoder.eof or decoder.unused_data or decoder.unconsumed_tail:
                raise ValueError("Compressed block length or boundary mismatch")
            offset += compressed
            total += raw
            blocks += 1
    if not total:
        raise ValueError("Missing recording payload")
    return {"version": version, "recorded_utc": recorded.isoformat(), "duration_ms": duration,
            "sha256": hashlib.sha256(data).hexdigest(), "embedded_md5_valid": True,
            "blocks": blocks, "payload_bytes": total}


def inspect_file(path):
    with Path(path).open("rb") as stream:
        data = stream.read(MAX_FILE + 1)
    return inspect_bytes(data)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("recording", type=Path)
    args = parser.parse_args()
    try:
        print(json.dumps(inspect_file(args.recording), indent=2))
    except (ValueError, OSError) as exc:
        parser.exit(1, f"Integrity check failed: {exc}\n")


if __name__ == "__main__":
    main()
