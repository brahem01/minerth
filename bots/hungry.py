"""Starter Minerth bot.

Keep strategy separate from protocol parsing as the project grows.
"""

import argparse
import socket


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Run the Minerth starter bot")
    parser.add_argument("-n", "--team", required=True)
    parser.add_argument("-p", "--port", type=int, default=4040)
    parser.add_argument("-H", "--host", default="localhost")
    return parser.parse_args()


def main() -> None:
    args = parse_args()
    with socket.create_connection((args.host, args.port)) as connection:
        connection.settimeout(1.0)
        stream = connection.makefile("rwb", buffering=0)
        welcome = stream.readline()
        if welcome.strip() != b"WELCOME":
            raise RuntimeError(f"unexpected server greeting: {welcome!r}")

        stream.write(args.team.encode("utf-8") + b"\n")
        print("Connected to Minerth; strategy implementation pending.")


if __name__ == "__main__":
    main()
