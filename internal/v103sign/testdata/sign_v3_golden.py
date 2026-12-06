#!/usr/bin/env python3
"""Independent oracle for stable sign_v3 request fields.

Reference contract: xiaobei206/openhongguo v1.0.7, commit
d4080728a1ee077ac776314e3a33b9d9b39b1146, internal/protocol/sign/request_v3.go
and playback.go. This script intentionally depends only on the Python standard
library; it does not import or execute the Core Go implementation.
"""
import base64
import hashlib
import json
import struct

MASK32 = 0xFFFFFFFF
MASK64 = 0xFFFFFFFFFFFFFFFF
APP_ID = "8662"
CHANNEL_ID = "1588093228"
SDK_CODE = 67503104
NOW_MILLIS = 1_800_000_000_123
GORGON_RANDOM = 0x1234
LADON_NONCE = 0x50607080 | 1  # sign_v3 entropy nonce is forced odd
LICENSE_ID = "1611921764"
PAIRS = [
    ("aid", "8662"),
    ("device_id", "7100000000000011"),
    ("iid", "7100000000000012"),
    ("device_type", "25053RT47C"),
    ("version_name", "7.4.3.32"),
    ("channel", "update_64"),
]


def encode_component(value):
    safe = b"_.-~*"
    out = []
    for byte in value.encode("utf-8"):
        if (48 <= byte <= 57) or (65 <= byte <= 90) or (97 <= byte <= 122) or byte in safe:
            out.append(chr(byte))
        else:
            out.append("%%%02X" % byte)
    return "".join(out)


def encode_query(pairs):
    return "&".join(encode_component(k) + "=" + encode_component(v) for k, v in pairs)


def get_iv(iv, data):
    value = iv
    for index, byte in enumerate(data):
        if index % 2 == 0:
            value = ((value >> 4) ^ value ^ (value << 6) ^ byte) & MASK32
        else:
            inner = ((value >> 7) ^ value ^ (byte | ((value << 12) & MASK32))) & MASK32
            value = (~inner) & MASK32
    return value


def branch_of(query_sm3, body_md5, timestamp_le):
    iv = get_iv(get_iv(get_iv(0x20230928, query_sm3), body_md5), timestamp_le)
    low = iv & 15
    return low - ((low * 171) >> 9) * 3


def select_query():
    timestamp = NOW_MILLIS // 1000
    for offset in range(128):
        pairs = PAIRS + [
            ("ts", str(timestamp)),
            ("_rticket", str(NOW_MILLIS + offset)),
        ]
        query = encode_query(pairs)
        digest = hashlib.new("sm3", query.encode("ascii")).digest()
        if branch_of(digest, bytes(16), struct.pack("<I", timestamp & MASK32)) == 0:
            return query
    raise RuntimeError("no branch-0 ticket in 128 candidates")


def reverse_bits(value):
    result = 0
    for index in range(8):
        result = ((result << 1) | ((value >> index) & 1)) & 0xFF
    return result


def rc4_gorgon(data, key):
    state = list(range(256))
    j = 0
    for i in range(256):
        j = (j + state[i] + key[i % len(key)]) & 0xFF
        # The pinned Gorgon transform uses assignment rather than RC4's swap.
        state[i] = state[j]
    output = []
    i = j = 0
    for value in data:
        i += 1
        x = state[i & 0xFF]
        j += x
        y = state[j & 0xFF]
        state[i & 0xFF] = y
        output.append(value ^ state[(y + y) & 0xFF])
    return output


def gorgon(query):
    query_md5 = hashlib.md5(query.encode("ascii")).digest()
    data = query_md5[:4] + bytes(8) + struct.pack("<I", SDK_CODE) + struct.pack(">I", NOW_MILLIS // 1000)
    key = bytes([
        0x4A, 0, 0x16, (GORGON_RANDOM >> 8) & 0xFF,
        0x47, 0x6C, 0, GORGON_RANDOM & 0xFF,
    ])
    output = rc4_gorgon(data, key)
    for index in range(len(output)):
        value = output[index]
        swapped = ((value >> 4) | (value << 4)) & 0xFF
        next_value = output[index + 1] if index + 1 < len(output) else output[0]
        output[index] = (~(reverse_bits(next_value ^ swapped) ^ 20)) & 0xFF
    prefix = bytes([0x84, 0x04, GORGON_RANDOM & 0xFF, (GORGON_RANDOM >> 8) & 0xFF, 0, 0])
    return (prefix + bytes(output)).hex()


def ror64(value, count):
    count &= 63
    if count == 0:
        return value & MASK64
    return ((value >> count) | (value << (64 - count))) & MASK64


def rol64(value, count):
    count &= 63
    if count == 0:
        return value & MASK64
    return ((value << count) | (value >> (64 - count))) & MASK64


def ladon():
    """Independent port of the pinned Ladon 34-round ARX envelope."""
    seed = struct.pack("<I", LADON_NONCE)
    digest = hashlib.md5(seed + APP_ID.encode("ascii")).digest()
    # The profile expands the ASCII MD5 hex digest, not the raw digest bytes.
    hex_key = digest.hex().encode("ascii")
    k = int.from_bytes(hex_key[:8], "little")
    pending = [
        int.from_bytes(hex_key[8:16], "little"),
        int.from_bytes(hex_key[16:24], "little"),
        int.from_bytes(hex_key[24:32], "little"),
    ]
    round_keys = []
    for index in range(34):
        round_keys.append(k)
        value = (ror64(pending[0], 8) + k) & MASK64
        value ^= index
        pending = [pending[1], pending[2], value]
        k = value ^ rol64(k, 3)

    plain = f"{NOW_MILLIS // 1000}-{LICENSE_ID}-{APP_ID}".encode("ascii")
    padding = 16 - (len(plain) % 16)
    plain = bytearray(plain + bytes([padding]) * padding)
    for offset in range(0, len(plain), 16):
        left = int.from_bytes(plain[offset:offset + 8], "little")
        right = int.from_bytes(plain[offset + 8:offset + 16], "little")
        for round_key in round_keys:
            right = (round_key ^ ((left + ror64(right, 8)) & MASK64)) & MASK64
            left = (right ^ rol64(left, 3)) & MASK64
        plain[offset:offset + 8] = left.to_bytes(8, "little")
        plain[offset + 8:offset + 16] = right.to_bytes(8, "little")
    return base64.b64encode(seed + plain).decode("ascii")


def helios():
    seed = struct.pack("<I", GORGON_RANDOM) + APP_ID.encode("ascii")
    ascii_hex = hashlib.md5(seed).hexdigest().encode("ascii")
    words = [int.from_bytes(ascii_hex[i * 8:(i + 1) * 8], "little") for i in range(4)]

    table = [words[0]]
    b0, b8 = words[0], words[1]
    queue = list(words[2:])
    for index in range(34):
        x8 = (ror64(b8, 8) + b0) & MASK64
        x8 ^= index
        queue.append(x8)
        x8 ^= ror64(b0, 61)
        table.append(x8)
        b0 = x8
        b8 = queue.pop(0)

    text = f"{NOW_MILLIS // 1000}-{CHANNEL_ID}-{APP_ID}".encode("ascii")
    fill = 16 - (len(text) % 16)
    size = ((len(text) + 1 + 15) // 16) * 16
    padded = bytearray([fill] * size)
    padded[:len(text)] = text
    output = bytearray()
    for offset in range(0, len(padded), 16):
        chunk = padded[offset:offset + 16]
        a = int.from_bytes(chunk[:8], "little")
        b = int.from_bytes(chunk[8:], "little")
        for key_word in table[:34]:
            b = (key_word ^ ((a + ror64(b, 8)) & MASK64)) & MASK64
            a = (b ^ ror64(a, 61)) & MASK64
        output.extend(a.to_bytes(8, "little"))
        output.extend(b.to_bytes(8, "little"))
    return base64.b64encode(struct.pack("<I", GORGON_RANDOM) + output).decode("ascii")


def main():
    query = select_query()
    actual = {
        "query": query,
        "x_gorgon": gorgon(query),
        "x_helios": helios(),
        "x_ladon": ladon(),
    }
    expected = {
        "query": "aid=8662&device_id=7100000000000011&iid=7100000000000012&device_type=25053RT47C&version_name=7.4.3.32&channel=update_64&ts=1800000000&_rticket=1800000000124",
        "x_gorgon": "8404341200006054f1d3bfe2dd90abd52ffdaa16feece34d7db2",
        "x_helios": "NBIAAOoj5BKaVw1SCQR0PFpCv0mAvv9JmCn+a0B0j+sA/7fW",
        "x_ladon": "gXBgUBkBaiNZvzaaX2KYEYijNaSZDPiiR8mfARpcw4Gb+gua",
    }
    if actual != expected:
        raise SystemExit("independent sign_v3 vector drifted:\n" + json.dumps(actual, indent=2, sort_keys=True))
    if __import__("sys").argv[1:] == ["--check"]:
        print("independent sign_v3 stable-vector check: PASS")
        return
    if __import__("sys").argv[1:]:
        raise SystemExit("usage: sign_v3_golden.py [--check]")
    print(json.dumps(actual, indent=2, sort_keys=True))


if __name__ == "__main__":
    main()
