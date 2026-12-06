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




# Argus 551 constants and pure-Python AES/SIMON implementation, independent of Go.
ARGUS_SIGN_KEY = bytes.fromhex("fc78e0a9657a0c748ce51559903ccf03510e51d3cff232d71343e88a321c5304")
ARGUS_AES_KEY = bytes.fromhex("d31e3718288a1027baab59f146a09a9c")
ARGUS_AES_IV = bytes.fromhex("ea180a0336ed352fcd24e4d50018ae54")
ARGUS_MASK = bytes([0xf2, 0xf7, 0xfc, 0xff, 0xf2, 0xf7, 0xfc, 0xff])
ARGUS_TAIL = bytes([0xea, 0xfb, 0x2c, 0xfe, 0x85, 0x68, 0x51, 0x91, 0x54])
ARGUS_LICENSE_ID = "1611921764"

AES_SBOX = bytes.fromhex(
    "637c777bf26b6fc53001672bfed7ab76"
    "ca82c97dfa5947f0add4a2af9ca472c0"
    "b7fd9326363ff7cc34a5e5f171d83115"
    "04c723c31896059a071280e2eb27b275"
    "09832c1a1b6e5aa0523bd6b329e32f84"
    "53d100ed20fcb15b6acbbe394a4c58cf"
    "d0efaafb434d338545f9027f503c9fa8"
    "51a3408f929d38f5bcb6da2110fff3d2"
    "cd0c13ec5f974417c4a77e3d645d1973"
    "60814fdc222a908846eeb814de5e0bdb"
    "e0323a0a4906245cc2d3ac629195e479"
    "e7c8376d8dd54ea96c56f4ea657aae08"
    "ba78252e1ca6b4c6e8dd741f4bbd8b8a"
    "703eb5664803f60e613557b986c11d9e"
    "e1f8981169d98e949b1e87e9ce5528df"
    "8ca1890dbfe6426841992d0fb054bb16"
)

def _rol8(x, n):
    return ((x << n) | (x >> (8 - n))) & 0xff

def _rol32(x, n):
    n &= 31
    return x & MASK32 if n == 0 else ((x << n) | (x >> (32 - n))) & MASK32

def _ror32(x, n):
    n &= 31
    return x & MASK32 if n == 0 else ((x >> n) | (x << (32 - n))) & MASK32

def _rol64(x, n):
    n &= 63
    return x & MASK64 if n == 0 else ((x << n) | (x >> (64 - n))) & MASK64

def _ror64(x, n):
    n &= 63
    return x & MASK64 if n == 0 else ((x >> n) | (x << (64 - n))) & MASK64

def _pb_varint(value):
    value &= MASK64
    out = bytearray()
    while value > 127:
        out.append((value & 127) | 128)
        value >>= 7
    out.append(value)
    return bytes(out)

def _pb_key(tag, wire):
    return _pb_varint((tag << 3) | wire)

def _pb_varint_field(tag, value):
    return _pb_key(tag, 0) + _pb_varint(value)

def _pb_bytes(tag, data):
    return _pb_key(tag, 2) + _pb_varint(len(data)) + data

def _pb_string(tag, value):
    return _pb_bytes(tag, value.encode("utf-8"))

def _pkcs7(data):
    pad = 16 - (len(data) % 16)
    return data + bytes([pad]) * pad

def _aes_expand_key_128(key):
    if len(key) != 16:
        raise ValueError("AES-128 key must be 16 bytes")
    expanded = bytearray(key)
    rcon = 1
    while len(expanded) < 176:
        temp = list(expanded[-4:])
        if len(expanded) % 16 == 0:
            temp = temp[1:] + temp[:1]
            temp = [AES_SBOX[x] for x in temp]
            temp[0] ^= rcon
            rcon = ((rcon << 1) ^ (0x11b if rcon & 0x80 else 0)) & 0xff
        for value in temp:
            expanded.append(expanded[-16] ^ value)
    return [bytes(expanded[i:i+16]) for i in range(0, 176, 16)]

def _aes_xtime(x):
    return ((x << 1) ^ (0x11b if x & 0x80 else 0)) & 0xff

def _aes_block_encrypt(block, round_keys):
    # State is the AES column-major 4x4 byte matrix flattened by columns.
    state = list(block)
    state = [a ^ b for a, b in zip(state, round_keys[0])]
    for rnd in range(1, 11):
        state = [AES_SBOX[x] for x in state]
        old = state[:]
        for row in range(4):
            for col in range(4):
                state[4*col + row] = old[4*((col + row) & 3) + row]
        if rnd != 10:
            for col in range(4):
                at = 4 * col
                a0, a1, a2, a3 = state[at:at+4]
                total = a0 ^ a1 ^ a2 ^ a3
                state[at]   = a0 ^ total ^ _aes_xtime(a0 ^ a1)
                state[at+1] = a1 ^ total ^ _aes_xtime(a1 ^ a2)
                state[at+2] = a2 ^ total ^ _aes_xtime(a2 ^ a3)
                state[at+3] = a3 ^ total ^ _aes_xtime(a3 ^ a0)
        state = [a ^ b for a, b in zip(state, round_keys[rnd])]
    return bytes(state)

def _aes_cbc_encrypt(data, key, iv):
    if len(data) % 16:
        raise ValueError("AES-CBC input must be block aligned")
    round_keys = _aes_expand_key_128(key)
    previous = iv
    output = bytearray()
    for offset in range(0, len(data), 16):
        block = bytes(a ^ b for a, b in zip(data[offset:offset+16], previous))
        previous = _aes_block_encrypt(block, round_keys)
        output.extend(previous)
    return bytes(output)

def _simon_keys():
    z = 0x3dc94c3a046d678b
    keys = [int.from_bytes(ARGUS_SIGN_KEY[i*8:i*8+8], "little") for i in range(4)]
    for i in range(4, 72):
        x = _ror64(keys[i-1], 3) ^ keys[i-3]
        x ^= _ror64(x, 1)
        keys.append((~keys[i-4] ^ x ^ ((z >> ((i-4) % 62)) & 1) ^ 3) & MASK64)
    return keys

def _simon_encrypt(data):
    keys = _simon_keys()
    out = bytearray(data)
    for offset in range(0, len(out), 16):
        left = int.from_bytes(out[offset:offset+8], "little")
        right = int.from_bytes(out[offset+8:offset+16], "little")
        for key in keys:
            left, right = right, (
                left ^ (_rol64(right, 1) & _rol64(right, 8)) ^ _rol64(right, 2) ^ key
            ) & MASK64
        out[offset:offset+8] = left.to_bytes(8, "little")
        out[offset+8:offset+16] = right.to_bytes(8, "little")
    return bytes(out)

def _argus(query):
    values = {}
    from urllib.parse import parse_qsl
    for key, value in parse_qsl(query, keep_blank_values=True):
        if key not in values:
            values[key] = value
    aid = values.get("aid") or APP_ID
    device_id = values["device_id"]
    install_id = values.get("iid", "")
    device_type = values.get("device_type") or "NX551J"
    version_name = values.get("version_name", "")
    now_sec = NOW_MILLIS // 1000
    nonce = 0x10203040 | 1

    body_hash = hashlib.new("sm3", bytes(16)).digest()
    query_hash = hashlib.new("sm3", query.encode("ascii")).digest()
    counters = (
        _pb_varint_field(1, 1) + _pb_varint_field(2, 1) +
        _pb_varint_field(3, 1) + _pb_varint_field(7, 0xc792eccc)
    )
    device = (
        _pb_string(1, device_type) + _pb_varint_field(2, 8196) +
        _pb_varint_field(4, 0x80e0d800)
    )
    bean = b"".join([
        _pb_varint_field(1, 1077940818),
        _pb_varint_field(2, 2),
        _pb_varint_field(3, nonce),
        _pb_string(4, aid),
        _pb_string(5, device_id),
        _pb_string(6, ARGUS_LICENSE_ID),
        _pb_string(7, version_name),
        _pb_string(8, "v04.04.05-ov-android"),
        _pb_varint_field(9, 134744640),
        _pb_bytes(10, bytes(8)),
        _pb_varint_field(11, 0),
        _pb_varint_field(12, (now_sec << 1) & MASK32),
        _pb_bytes(13, body_hash[:6]),
        _pb_bytes(14, query_hash[:6]),
        _pb_bytes(15, counters),
        _pb_string(16, install_id),
        _pb_string(20, "none"),
        _pb_varint_field(21, 738),
        _pb_bytes(23, device),
        _pb_varint_field(25, 2),
    ])
    plain = _simon_encrypt(_pkcs7(bean))
    frame = bytearray(ARGUS_MASK + plain + ARGUS_TAIL)
    for i in range(len(ARGUS_MASK), len(frame)):
        frame[i] ^= ARGUS_MASK[i % len(ARGUS_MASK)]
    frame.reverse()
    frame = _pkcs7(bytes(frame) + b"ao")
    encrypted = _aes_cbc_encrypt(frame, ARGUS_AES_KEY, ARGUS_AES_IV)
    return base64.b64encode(b"\xf2\x81" + encrypted).decode("ascii")


# Medusa v3: standalone Python implementation of branch-0 F13, the protobuf
# envelope, XMXOR and the profile AES transform. No Core Go code is executed.
MEDUSA_SIGN_KEY = bytes.fromhex("8ebdfa3806ecc5cee79423e6029ed82540bc2218bb7eaef71cb691f7aa8aa2f5")
MEDUSA_AES_KEY = bytes.fromhex("f1593376766ea98d34f31b057a9d5be4")
MEDUSA_AES_IV = bytes.fromhex("1fe109a4125283f418de9e051a969e12")
MEDUSA_FIXED1 = bytes.fromhex("f7e85ffad7d7dc3bd62ac87057cf6118")
MEDUSA_VERSION = bytes.fromhex("03000000f7e85ffad7d7dc3bd62ac87057cf6118")
BRANCH0_IV = [0xc4a78580, 0xb3c0fd39, 0xc58c5686, 0xc9aa3ba7, 0xf5a7adf2, 0x963c2ed1]
BRANCH0_TT = [
    0xebb64faf, 0x07aadcc2, 0xcf3187bf, 0xe01138ff, 0x6d0bfcff, 0x5a30a3be, 0xb41ad638, 0x34180eb8,
    0xf233eb6f, 0xb1a584cc, 0xccc30dc7, 0x47d1db51, 0xd55653de, 0x70a84fa1, 0x57473c12, 0xf76f0288,
    0x2c077f0a, 0xda0dcad0, 0xfbb86f6c, 0xfdc4cf00, 0x688a020d, 0xe676c6a6, 0x8cd6338b, 0x1a3c8d0e,
    0xcce8b06b, 0x6ad0ed0b, 0xa0522717, 0xdc71ac83, 0x2285db71, 0xd5b4dda6, 0x736f8650, 0x6560306c,
    0x617ce2a6, 0xe423417e, 0x0a40e143, 0x544e4032, 0x88dffb2a, 0x716c1ae0, 0x4c467a88, 0x05b23bb3,
    0xe1d0b866, 0xbaa3dcb8, 0xae3374d3, 0xc3381a50, 0x1702f75b, 0xfe6da368, 0xf0b4cf48, 0x4e0ffbb8,
    0x72aad10d, 0x26c53a3d, 0xf2bce0f6, 0xb4557581, 0x4a257fdd, 0x8c3182a2, 0xab0b3b86, 0x3d5dfb14,
    0x4f103634, 0xd37b52d7, 0x444eff16, 0xeb0a33d1, 0x6ca86f6e, 0x00284ba7, 0x08387cfa, 0x5fb37586,
]
BRANCH0_INIT = [
    0x7aba4fc8, 0x67166507, 0x6403fa00, 0x340f512f,
    984304912, 3005047866, 2874125293, 2152413264,
]
BRANCH0_ROUNDS = [
    [101, 5, 7, 6, 3, 2, 1, 0, 5, 4, 3],
    [96, 0, 6, 7, 5, 3, 2, 1, 5, 4, 4],
    [96, 7, 6, 2, 1, 4, 0, 5, 4, 3, 5],
    [99, 3, 6, 2, 4, 5, 1, 0, 0, 7, 6],
    [96, 0, 5, 6, 7, 3, 1, 2, 5, 4, 4],
    [100, 2, 0, 3, 5, 4, 6, 7, 2, 1, 5],
]
AES_CON2 = [[1,0,2,3],[2,0,3,1],[0,1,3,2],[1,0,2,3]]
AES_ORDER = [
    [0,9,14,11,4,13,2,7,8,1,6,15,12,5,10,3],
    [0,9,14,15,4,13,2,7,8,1,6,3,12,5,10,11],
    [0,9,14,7,4,13,2,11,8,1,6,3,12,5,10,15],
    [0,9,14,11,4,13,2,7,8,1,6,15,12,5,10,3],
]
AES_INIT_WORD = [0xca025ddc, 0x823dc546, 0xc9420583, 0xc298225f]
MEDUSA_SBOX = base64.b64decode("+n0Ia5xZs0sEXznQOEqRmQBnpiCf9U2Ccybu3xhmgzOAAxn72f6uqqmwUsYL83klTni0NqxdGieeiNu9PGPsSRXBMB/cuFbUbM3KCUPINaPvHvSW0vwOcnuUhNHqRVpiAj/TEoE0K91+5ijypUYTATsh9mE3KSoN7Yyvv51cuyR2D3XkU4nhmI2xmmVwT1RMWKtub4sjxAcRDLrPoKSO2AU9FLLadMPX577Wf95IFj6FkKFVt3dCIsmGUC4X+WQxLJvxbRxEaOPpqJOXyzJX6+Vxaq3AzMfF/WAdoi1Hp+JRaV56zgpBtpWP97mH4DoGEIq1+FvV8LyS/3wvwugbQOwb2r26mJEMsiuDQTRn+wrYdrVGBVlhI3WQhyrjUBVMrLF5667llUcEaPCGPVGLD8qO5LlO8hKCvA7V9+8oJc9bXelqVQLhM76T5/WtnT45JKji+hdX0HoNCDDWuKON/QeaxB5uImSX0h2wv0VmP2zd2yeApxHcpsVS+MC2yFwAc2B7oBkTqsk1SEvTpM2fmfMQREBUfin0Bh+iq6EvPPavhWI2IX9e3yAas7Tm/3KEj2UmlFp36kN4x0rMLBRrxuh0U/zUHM4xcAMYjJY4MonxOl/X+alpt2M3WMI7w3HLnpIBigtNiJu7T21v4P6lSd5WFgntnMEt7oF92XzRLkJbTcGmXepE/UVOG6E/0YnhfS+q26utWcuxzpooyeD2cDlK1/8w9d28VzsRjbLuALbmGlp8+d7EzS6Au7lMpZ+ECMZvQmzwJ+eLOpxR+2chdUExp8ogQyq3v9l68rX4jCwjg0+PYKAEEzcU4wHFY2ZcdIHfWL1okD3SszT0GZMyKdZJrg1L2AeerB4tC0C4crp2EHGo5FYdSP7lwkeR2ocmnR+Ia8CYviUJlzOjhRZef9xuVOn3qcjow3fQgivsAmKKkg4+sA8F8/GWeDiGNhg8JM8KtFPMYWWkx5TVFX5t73kiNRJqjlIGVXtGZFCV4gzt0xcDopuZ6xz8r9Rzafpf9ywev8jh8592gHFIqpStZPuJxmDDMrNN0uBE3V+oscdoIzTJbRJ/t+sVvqnReJOgDJKk10fjisJwqyZBmnmn2BSFj8BvVtCMEbkuPOKdzw7eA11GPs04Qw8zWtkaZWwiO/wwpojqN6K0jY5RnNZA7vn4hPSul+nKCkVnVwQvg1zVxcSCtqORmB9KrJaBbssbCQivGJVJfVTt+hYxOtq4ZvWl8f4QAQZ0zGPffCgl9s6yT4vlvIdpu4YhBwA25wtQWZsc6GJYGWHyvSdeuh3mmUI9DSq13Fsp8C1MU3tqc04/df9LoTUXVXI5INOw/e8C7Hd+5CvbkMEFnnrUUmskEw==")

def _sum_md5(data):
    check = 0x20220420
    for i in range(12):
        if i % 2 == 0:
            temp = (check >> 3) ^ check
            check = (data[i] ^ ((check << 7) & MASK32)) & MASK32
        else:
            temp = (check >> 5) ^ check
            check = (data[i] | ((check << 11) & MASK32)) & MASK32
            check = (~check) & MASK32
        check ^= temp
        check &= MASK32
    return ((check | 4) ^ 0x01000000) & MASK32

def _hash_f13_branch0(query_sm3, body_md5, ts_le, khronos):
    iv = get_iv(get_iv(get_iv(0x20230928, query_sm3), body_md5), ts_le)
    low = iv & 15
    iv_v0 = (low * 171) >> 9
    branch = low - iv_v0 * 3
    if branch != 0:
        raise ValueError("golden query unexpectedly stopped selecting F13 branch 0")
    iv_v1 = BRANCH0_IV[min(iv_v0, len(BRANCH0_IV)-1)]
    count_v1 = (iv_v1 + khronos + 1) & 255
    count_v2 = (iv_v1 + khronos) & MASK32
    tt = [_ror32(v, count_v1) for v in BRANCH0_TT]
    n0 = (count_v2 + 2) & 7
    seed = bytes([0xfa, 0x45, 0x61, 0xd7])
    pad = bytes([(((v | (v << 8)) >> n0) & 255) for v in seed])
    data = query_sm3 + body_md5 + ts_le + pad + bytes.fromhex("00000000000001a0")
    words = [int.from_bytes(data[i:i+4], "big") for i in range(0, len(data), 4)]
    di0 = words[0]
    for i in range(112):
        di1 = words[i+1]
        di14 = words[i+14]
        r1 = _rol32(di1, 14) ^ _rol32(di1, 25) ^ (di1 >> 3)
        r2 = _rol32(di14, 13) ^ _rol32(di14, 15) ^ (di14 >> 10)
        words.append((di0 + words[i+9] + r1 + r2) & MASK32)
        di0 = di1
    init = [_ror32(v, count_v2 & 31) for v in BRANCH0_INIT]
    state = init[:]
    rounds = BRANCH0_ROUNDS[iv_v0]
    for i in range(rounds[0]):
        base = (iv_v1 + i) & MASK32
        w = words[base & 127]
        idx = rounds
        n1 = (((state[idx[3]] ^ state[idx[4]]) & state[idx[1]]) ^ state[idx[3]]) & MASK32
        n2 = _rol32(state[idx[1]], 26) ^ _rol32(state[idx[1]], 21) ^ _rol32(state[idx[1]], 7)
        n4 = (w + n1 + n2 + tt[base & 63] + state[idx[5]]) & MASK32
        n5 = _rol32(state[idx[2]], 30) ^ _rol32(state[idx[2]], 19) ^ _rol32(state[idx[2]], 10)
        n6 = ((state[idx[2]] & state[idx[6]]) | ((state[idx[2]] | state[idx[6]]) & state[idx[7]])) & MASK32
        n7 = (n5 + n6) & MASK32
        old = state[idx[9]]
        state = [state[-1]] + state[:-1]
        state[idx[10]] = (n7 + n4) & MASK32
        state[idx[8]] = (old + n4) & MASK32
    ret = b"".join(((state[i] + init[i]) & MASK32).to_bytes(4, "big") for i in range(8))
    mixed = bytes(ret[i] ^ ret[16+i] for i in range(16))
    return mixed + _sum_md5(mixed).to_bytes(4, "little")

def _proto_sint(tag, value):
    zigzag = ((value << 1) ^ (value >> 63)) & MASK64
    return _pb_varint_field(tag, zigzag)

def _proto_float(tag, value):
    return _pb_key(tag, 5) + struct.pack("<f", value)

def _device_proto(device_id):
    fields = [
        _proto_sint(1, 1), _proto_sint(2, 2), _pb_string(3, APP_ID),
        _pb_string(4, device_id), _pb_string(5, "Ai6svO3PyrwDOUSmO6ZcResxu"),
        _pb_string(6, "!noperm!"), _proto_sint(7, -888888),
        _proto_sint(8, -888888), _proto_sint(9, 3), _proto_sint(10, -888888),
        _pb_string(11, "!notset!"), _pb_string(12, "Asia/Shanghai,8"),
        _pb_string(13, "zh_CN"), _proto_sint(14, 4),
        _proto_float(16, 255.24993896484375), _proto_float(17, 35.58599090576172),
        _proto_float(18, 3.467449188232422), _proto_float(19, 3.467449188232422),
        _proto_float(20, 255.1754913330078), _proto_float(21, 42.17544174194336),
        _pb_string(22, "16"), _proto_sint(23, 41), _proto_sint(24, 36),
        _proto_sint(25, 1728388016635), _proto_sint(26, 1728388016635),
        _proto_sint(27, 1728388016635), _proto_sint(28, 1728388016637),
        _proto_sint(29, -1), _pb_string(30, "25053RT47C"),
        _pb_string(31, "Redmi"), _pb_string(32, "25053RT47C"),
        _pb_string(33, "25053RT47C"), _pb_string(34, "Xiaomi"),
        _pb_string(35, "Redmi"), _pb_string(36, "Redmi"), _proto_sint(38, 31),
    ]
    return b"".join(fields)

def _xmxor(data, key):
    n = len(data)
    encoded = bytearray(n)
    for i in range(n):
        at = (i * 4) & 28
        d0, d1 = key[at], key[at+1]
        d2 = ((((data[i] << 4) | (data[i] >> 4)) & 255) + d0) & 255
        d2 = ((~d2) ^ d1) & 255
        d2 = _rol8(d2, 3)
        d2 = ((d2 + d1) & 255) ^ d0
        encoded[n-i-1] = (~d2) & 255
    last = encoded[n-1] ^ encoded[n-2]
    first = encoded[0]
    encoded[0] = ((~last) + first) & 255
    encoded[1] = ((encoded[0] ^ encoded[n-1] ^ 254) + encoded[1]) & 255
    shifted = _rol8(encoded[1], 3)
    fix2 = (((last - first) & 255) ^ (shifted ^ 2)) & 255
    encoded[2] = (encoded[2] + fix2) & 255
    for i in range(n-4):
        sh = _rol8(encoded[i+2], 3)
        temp = (sh ^ encoded[i+1] ^ ((i+3) & 255)) & 255
        encoded[i+3] = ((~temp) + encoded[i+3]) & 255
    encoded[n-1] ^= encoded[n-2]
    total = sum(encoded[1:]) & MASK32
    encoded[0] = ((encoded[0] ^ encoded[1]) + total) & 255
    return bytes(encoded)

def _medusa_key_hash(random_value):
    buf = MEDUSA_SIGN_KEY + struct.pack("<I", random_value) + MEDUSA_SIGN_KEY
    digest = hashlib.new("sm3", buf).digest()
    d1 = (random_value >> 16) & 255
    d2 = ((d1 << 11) | (random_value >> 24)) & MASK32
    d2 ^= d1 >> 5
    d2 ^= d1
    d2 = (~d2) & MASK32
    return digest, struct.pack("<I", d2)

def _medusa_aes_keys(key, word):
    initial = struct.pack("<I", AES_INIT_WORD[word]) * 4
    expanded = bytearray(a ^ b for a, b in zip(initial, key))
    expanded.extend(bytes(32))
    rounds = 8
    box = MEDUSA_SBOX[word*256:(word+1)*256]
    for i in range(4, 12):
        at = 4 * (i-1)
        a, b, c, d = expanded[at:at+4]
        if i & 3 == 0:
            t = ((AES_INIT_WORD[word] >> (rounds & 24)) ^ box[b]) & 255
            a, b, c, d = t, box[c], box[d], box[a]
        rounds += 2
        expanded[at+4] = a ^ expanded[at-12]
        expanded[at+5] = b ^ expanded[at-11]
        expanded[at+6] = c ^ expanded[at-10]
        expanded[at+7] = d ^ expanded[at-9]
    return [bytes(expanded[i*4:i*4+4]) for i in range(12)]

def _medusa_xor(data, key):
    return bytes(value ^ key[i % len(key)] for i, value in enumerate(data))

def _medusa_add_con(state, keys, con2):
    for i in range(4):
        for j in range(4):
            state[i][j] ^= keys[i][con2[j]]

def _medusa_block(value, box, con2, order, keys):
    state = [list(value[i*4:i*4+4]) for i in range(4)]
    _medusa_add_con(state, keys[0:4], con2)
    for rnd in range(1, 3):
        for i in range(4):
            for j in range(4):
                state[i][j] = box[state[i][j]]
        old = [row[:] for row in state]
        for i in range(4):
            state[i] = old[con2[i]][:]
        flat = [item for row in state for item in row]
        for i in range(16):
            state[i//4][i%4] = flat[order[i]]
        if rnd == 1:
            old = [row[:] for row in state]
            for i in range(4):
                state[i] = [old[i][con2[j]] for j in range(4)]
            for col in range(4):
                t = state[0][col] ^ state[1][col] ^ state[2][col] ^ state[3][col]
                u = state[0][col]
                state[0][col] ^= t ^ _aes_xtime(state[0][col] ^ state[1][col])
                state[1][col] ^= t ^ _aes_xtime(state[1][col] ^ state[2][col])
                state[2][col] ^= t ^ _aes_xtime(state[2][col] ^ state[3][col])
                state[3][col] ^= t ^ _aes_xtime(state[3][col] ^ u)
        _medusa_add_con(state, keys[rnd*4:rnd*4+4], con2)
    for i in range(4):
        for j in range(4):
            state[i][j] ^= keys[4+i][j]
    return bytes(item for row in state for item in row)

def _medusa_aes_encrypt(data, khronos):
    word = khronos & 3
    box = MEDUSA_SBOX[word*256:(word+1)*256]
    con2 = AES_CON2[word]
    order = AES_ORDER[word]
    keys = _medusa_aes_keys(MEDUSA_AES_KEY, word)
    source = bytearray(data)
    plaintext = bytearray(32)
    for i in range(31):
        at = i * 8
        n0 = (source[at] >> 4) & 2
        n1 = n0 | (source[at+1] & 64)
        n2 = n1 | ((source[at+2] >> 2) & 1)
        n3 = n2 | ((source[at+3] << 3) & 128)
        n4 = n3 | ((source[at+4] >> 1) & 4)
        n5 = n4 | ((source[at+5] << 3) & 16)
        n6 = n5 | ((source[at+6] << 5) & 32)
        plaintext[i] = n6 | ((source[at+7] >> 4) & 8)
    plaintext[31] = 1
    blocks = bytearray()
    previous = MEDUSA_AES_IV
    for offset in range(0, 32, 16):
        block = _medusa_xor(plaintext[offset:offset+16], previous)
        encrypted = _medusa_block(block, box, con2, order, keys)
        blocks.extend(encrypted)
        previous = encrypted
    out = source
    for i in range(31):
        at = i * 8
        k = blocks[i]
        out[at] = (out[at] & 0xdf) | ((k << 4) & 32)
        out[at+1] = (out[at+1] & 0xbf) | (k & 64)
        out[at+2] = (out[at+2] & 0xfb) | ((k << 2) & 4)
        out[at+3] = (out[at+3] & 0xef) | ((k >> 3) & 16)
        out[at+4] = (out[at+4] & 0xf7) | ((k + k) & 8)
        out[at+5] = (out[at+5] & 0xfd) | ((k >> 3) & 2)
        out[at+6] = (out[at+6] & 0xfe) | ((k >> 5) & 1)
        out[at+7] = (out[at+7] & 0x7f) | ((k << 4) & 128)
    return bytes([blocks[31]]) + bytes(out)

def _medusa(query, device_id, version_name):
    query_sm3 = hashlib.new("sm3", query.encode("ascii")).digest()
    body_md5 = bytes(16)
    ts_le = struct.pack("<I", NOW_MILLIS // 1000)
    query_body_ts = _hash_f13_branch0(query_sm3, body_md5, ts_le, NOW_MILLIS // 1000)
    check = (((query_sm3[0] & 63) << 14) | 0x18000001 | ((query_body_ts[0] & 63) << 8)) & MASK32
    nested = _proto_sint(1, 111) + _proto_sint(2, 10) + _proto_sint(3, 694367) + _proto_sint(5, 586952199)
    nested13 = _proto_sint(1, NOW_MILLIS // 1000) + _proto_sint(2, -2) + _proto_sint(4, 200)
    env = b"".join([
        _proto_sint(1, 103), _proto_sint(2, 146331399), _proto_sint(3, 146331396),
        _proto_sint(5, 7), _pb_string(6, "v04.06.04.03-bugfix"),
        _proto_sint(7, 11691), _pb_bytes(12, _device_proto(device_id)),
        _pb_bytes(13, nested13), _pb_string(14, version_name),
    ])
    query_hash = hashlib.new("sm3", query.encode("ascii") + body_md5 + b"none").digest()
    message = b"".join([
        _pb_bytes(1, MEDUSA_FIXED1), _proto_sint(2, 3), _proto_sint(3, 0x12345678),
        _pb_string(4, APP_ID), _pb_string(5, device_id), _pb_string(6, CHANNEL_ID),
        _pb_string(7, version_name), _pb_string(8, "v04.06.04-ml-android"),
        _proto_sint(9, 67503104), _pb_bytes(10, bytes(8)),
        _proto_sint(12, NOW_MILLIS // 1000), _pb_bytes(13, query_body_ts),
        _pb_bytes(14, query_sm3[:6]), _pb_bytes(15, nested),
        _pb_string(16, "AXYQOS6n2m60x1fVZHIrH3iol"),
        _proto_sint(17, NOW_MILLIS // 1000), _pb_bytes(19, query_hash),
        _pb_string(20, "none"), _proto_sint(21, 312), _pb_bytes(23, env),
        _pb_string(24, '{"cmr":16777216,"cmr2":16777216,"un_h":1879194040,"vpn":0,"kd":0,"fkd":3672518972,"pd":-1872573247,"dyn":"","do":0,"tk":true}'),
    ])
    key_hash, seed = _medusa_key_hash(0x87654321)
    transformed = _xmxor(message, key_hash)
    transformed = bytes(8) + transformed
    transformed = transformed[::-1]
    transformed = bytes(value ^ seed[(~i) & 3] for i, value in enumerate(transformed))
    packed = (
        b"\x35" + struct.pack("<I", 0x11223344) + struct.pack("<I", check) +
        transformed + bytes([(0x87654321 >> 16) & 255, (0x87654321 >> 24) & 255])
    )
    encrypted = _medusa_aes_encrypt(packed, NOW_MILLIS // 1000)
    prefix = b"".join(
        struct.pack("<I", int.from_bytes(MEDUSA_VERSION[i*4:i*4+4], "little") ^ (NOW_MILLIS // 1000))
        for i in range(5)
    )
    output = prefix + struct.pack("<H", 0x4321)[:2] + b"\x00\x01" + encrypted
    return base64.b64encode(output).decode("ascii")


def main():
    query = select_query()
    actual = {
        "query": query,
        "x_gorgon": gorgon(query),
        "x_helios": helios(),
        "x_ladon": ladon(),
        "x_argus": _argus(query),
        "x_medusa": _medusa(query, "7100000000000011", "7.4.3.32"),
    }
    expected = {
        "query": "aid=8662&device_id=7100000000000011&iid=7100000000000012&device_type=25053RT47C&version_name=7.4.3.32&channel=update_64&ts=1800000000&_rticket=1800000000124",
        "x_gorgon": "8404341200006054f1d3bfe2dd90abd52ffdaa16feece34d7db2",
        "x_helios": "NBIAAOoj5BKaVw1SCQR0PFpCv0mAvv9JmCn+a0B0j+sA/7fW",
        "x_ladon": "gXBgUBkBaiNZvzaaX2KYEYijNaSZDPiiR8mfARpcw4Gb+gua",
        "x_argus": "8oHyrVYEy1xDCDlx64ko40qCRBT7y6Vm3AX5Xs2tZKMmCNm8AzF4ltbVVIXixOtUjPsEdEpAlsim6MyfPyOBUyQWZHb1uUC+GQiTaj+Fh2e8Bccl5y0vG5IlU6kzTU2YMOIDLI7MlYSnGu/yI7yyXg743C8AsuX1j34tSNSiPOEE/s1OKdbiH2lfVPwCd9JBzCSoOL6569Gb28zXFDrpw/tOZQ2Tm36ig9zGrtHdTs4SECgxJ67Xf0AhqcpzOmLZX4ZFuj/h4rriV1j45uJyTr4aBMEYA5moghhIvFBpvsagX/uQ24588rhHXNO8BkCMhCU=",
        "x_medusa": "A9JJa/c6FpHXBZVQ1viBG1cdKHMhQwAB8jVENyIZA3KNGK+EMBCB0361tJQR/3jEZFFxFJPxLxN4qxWX4vh1ykdPu5URgrsA2UDKPtQdARSJzjdd11NVQEF1h6srymcVaOZHKgMYjpvxqk9Fz2ZUy8SqOzzqNvY152+GvvsWcY8hEAwHaySxpCekFmDK01cAnFp9HPntP0zwijH3nRb9yQcuW68PsDgKYcIaprZcSNda3xwlAJhObE5jhvsq/Qaq9hqY6QiE8ACs19VAJaDCzBdd741aBxNYSBZvzguvbMG5ckedutB2Svacg8LbE40f6LSmuPaBOT59He2NJY87vv09fegCC/Kgx8cvnjG7YfpJV1SstoVdFtWLjGvr5NWdI45hqC3RWAj19m46Ta+Uy8wr/19FainodrMwJHHqWhLCvQDBcRaUr96tMZZDY31/U4EmEI3Yrl9gM3tQuKRQxEZv3AzCQllKBkED6V9s2d9yIXnNDJuiYQjQu9rukfUzUXYBuKHP3Rf9g5nSsNLU6lHxWUY2D108eX4BuOdYOgEGuTm1L5x6EG8ennQmkCu3VX4XFZmKHV9eglSLZ45nxkYCzwOieAlgOphCAV3F9kJt98KyGDxSubKiJsnpTVHqHsbZsz1S9Tv01/SVSNz7oXy7m3IkYlrur3g8hPimSCLD19R8gW3XixEmCWtnefUnU6g6HsOA6Heslnhgvqn8GC4VP0Fbj+hwhdS+Rh0/Lhfi2HUUuFNGxH6U/B+WW6L69XnehISb1LdYZ1+SvSh2K+I+S+MSszf5u9CF0WL1Wg3BY7r7x0RQrd+CsCsN6lhd2kWcjN3U4cYEG8OpS5BFMBGHKIAgFrS+5ARLiNrrfbit2kaDamf0/Q6ifas+IrrfyCwz5T4vbo8utsmw9lybpQ26hss0J3qpRnMCf/u6RwJXIoc+VLwWcTSl1Bf/cBtTnrNjHFQKk4xq99AUiutVU84JU6OpdvWo2CJdBCQe//zXHv/812WH",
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
