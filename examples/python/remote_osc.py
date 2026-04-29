#!/usr/bin/env python3
"""Minimal Remote OSC Python example.

Sends randomized freq values to the Go client on /data and listens for
network-returned values on /test. This intentionally uses only the Python
standard library so it can run without installing OSC packages.
"""

from __future__ import annotations

import random
import socket
import struct
import threading
import time

CLIENT_HOST = "127.0.0.1"
CLIENT_PORT = 1337
APP_HOST = "127.0.0.1"
APP_PORT = 7770
NETWORK = "test"


def _pad4(data: bytes) -> bytes:
    return data + (b"\0" * ((4 - len(data) % 4) % 4))


def _osc_string(value: str) -> bytes:
    return _pad4(value.encode("utf-8") + b"\0")


def build_osc_message(address: str, args: list[object]) -> bytes:
    tags = ","
    payload = bytearray()

    for arg in args:
        if isinstance(arg, str):
            tags += "s"
            payload += _osc_string(arg)
        elif isinstance(arg, int):
            tags += "i"
            payload += struct.pack(">i", arg)
        elif isinstance(arg, float):
            tags += "f"
            payload += struct.pack(">f", arg)
        else:
            raise TypeError(f"unsupported OSC argument type: {type(arg).__name__}")

    return _osc_string(address) + _osc_string(tags) + bytes(payload)


def _read_osc_string(packet: bytes, offset: int) -> tuple[str, int]:
    end = packet.index(b"\0", offset)
    value = packet[offset:end].decode("utf-8")
    return value, (end + 4) & ~0x03


def parse_osc_message(packet: bytes) -> tuple[str, list[object]]:
    address, offset = _read_osc_string(packet, 0)
    tags, offset = _read_osc_string(packet, offset)
    if not tags.startswith(","):
        raise ValueError("OSC typetag string missing")

    args: list[object] = []
    for tag in tags[1:]:
        if tag == "s":
            value, offset = _read_osc_string(packet, offset)
            args.append(value)
        elif tag == "i":
            args.append(struct.unpack_from(">i", packet, offset)[0])
            offset += 4
        elif tag == "f":
            args.append(struct.unpack_from(">f", packet, offset)[0])
            offset += 4
        else:
            raise ValueError(f"unsupported OSC typetag: {tag}")

    return address, args


def receive_loop() -> None:
    sock = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    sock.bind((APP_HOST, APP_PORT))
    print(f"RX listening on {APP_HOST}:{APP_PORT}")

    while True:
        packet, source = sock.recvfrom(4096)
        try:
            address, args = parse_osc_message(packet)
        except Exception as exc:
            print(f"RX parse error from {source}: {exc}")
            continue

        print(f"RX {address} {args}")
        if address == f"/{NETWORK}" and len(args) >= 3:
            _userid, param, value, *_rest = args
            if param == "freq":
                print(f"received freq -> {value:.2f} Hz")
            elif param == "amp":
                print(f"received amp  -> {value:.3f}")


def send_loop() -> None:
    sock = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    print(f"TX sending /data freq values to {CLIENT_HOST}:{CLIENT_PORT}")

    while True:
        freq = random.uniform(180.0, 880.0)
        packet = build_osc_message("/data", ["freq", float(freq)])
        sock.sendto(packet, (CLIENT_HOST, CLIENT_PORT))
        print(f"TX /data ['freq', {freq:.2f}]")
        time.sleep(random.uniform(0.25, 2.0))


def main() -> None:
    receiver = threading.Thread(target=receive_loop, daemon=True)
    receiver.start()
    send_loop()


if __name__ == "__main__":
    main()
