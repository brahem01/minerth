"""WIWI: a sleepy, food-seeking, sociable Minerth bot."""

import argparse
import socket
import time


class Wiwi:
    def __init__(self, host: str, port: int, team: str) -> None:
        self.host = host
        self.port = port
        self.team = team
        self.sock: socket.socket | None = None
        self.reader = None
        self.width = 0
        self.height = 0
        self.explore_steps = 0
        self.alive = True

    def connect(self) -> None:
        self.sock = socket.create_connection((self.host, self.port))
        self.reader = self.sock.makefile("r", encoding="utf-8")
        welcome = self.read_line()
        if welcome != "WELCOME":
            raise ConnectionError(f"Unexpected handshake: {welcome}")

        self.sock.sendall(f"{self.team}\n".encode())
        slots = self.read_line()
        if slots == "ko" or slots.startswith("Error:"):
            raise ConnectionError(slots)

        dimensions = self.read_line()
        self.width, self.height = map(int, dimensions.split())
        print(f"WIWI joined team {self.team}")
        print(f"Available slots: {slots}")
        print(f"World: {self.width} x {self.height}")

    def read_line(self) -> str:
        line = self.reader.readline()
        if not line:
            self.alive = False
            raise ConnectionError("Server disconnected")
        return line.rstrip("\r\n")

    def handle_notification(self, message: str) -> None:
        if message.startswith("message "):
            print("WIWI received a message:", message)
        elif message.startswith("displaced "):
            print("WIWI was kicked:", message)
        elif message == "ritual_started":
            print("WIWI: A ritual has started!")
        elif message.startswith("ritual_finished "):
            print("WIWI leveled up:", message)
        elif message == "ritual_cancelled":
            print("WIWI: Ritual cancelled.")
        elif message == "dead":
            print("WIWI has starved.")
            self.alive = False
        elif message.startswith("winner "):
            print("Game winner:", message)
            self.alive = False

    def command(self, cmd: str) -> str | None:
        if not self.alive:
            return None

        self.sock.sendall((cmd + "\n").encode())
        while self.alive:
            response = self.read_line()
            if (
                response.startswith("message ")
                or response.startswith("displaced ")
                or response.startswith("ritual_")
                or response == "dead"
                or response.startswith("winner ")
            ):
                self.handle_notification(response)
                continue
            return response
        return None

    @staticmethod
    def parse_tiles(response: str | None) -> list[list[str]]:
        if not response or not response.startswith("{") or not response.endswith("}"):
            return []
        return [tile.strip().split() for tile in response[1:-1].split(",")]

    def get_inventory(self) -> dict[str, int]:
        response = self.command("inventory")
        if not response or not response.startswith("{") or not response.endswith("}"):
            return {}

        inventory = {}
        for item in response[1:-1].split(","):
            parts = item.strip().split()
            if len(parts) == 2:
                resource, count = parts
                inventory[resource] = int(count)
        return inventory

    @staticmethod
    def find_food(tiles: list[list[str]]) -> tuple[int, int] | None:
        if not tiles:
            return None
        if "food" in tiles[0]:
            return (0, 0)

        index = 1
        depth = 1
        while index < len(tiles):
            for lateral in range(-depth, depth + 1):
                if index >= len(tiles):
                    return None
                if "food" in tiles[index]:
                    return (depth, lateral)
                index += 1
            depth += 1
        return None

    def advance(self) -> str | None:
        return self.command("advance")

    def turn_right(self) -> str | None:
        return self.command("right")

    def turn_left(self) -> str | None:
        return self.command("left")

    def move_to_food(self, depth: int, lateral: int) -> bool:
        print("WIWI found food:", depth, lateral)
        if lateral > 0:
            if self.turn_right() != "ok":
                return False
            for _ in range(lateral):
                if self.advance() != "ok":
                    return False
            if self.turn_left() != "ok":
                return False
        elif lateral < 0:
            if self.turn_left() != "ok":
                return False
            for _ in range(abs(lateral)):
                if self.advance() != "ok":
                    return False
            if self.turn_right() != "ok":
                return False

        for _ in range(depth):
            if self.advance() != "ok":
                return False
        return True

    def greet(self) -> None:
        print("WIWI: Hello everyone! I come in peace.")
        self.command("broadcast WIWI says hello!")

    def think(self) -> None:
        inventory = self.get_inventory()
        print("WIWI inventory:", inventory)

        tiles = self.parse_tiles(self.command("see"))
        if not tiles:
            return

        food_position = self.find_food(tiles)
        if food_position is not None:
            depth, lateral = food_position
            if depth == 0:
                print("WIWI: FOOD FOUND! NOM NOM.")
                self.command("pick food")
            elif self.move_to_food(depth, lateral):
                self.command("pick food")
            return

        print("WIWI is sleepy... exploring.")
        self.explore_steps += 1
        if self.explore_steps % 3 == 0:
            self.turn_right()
        else:
            self.advance()

    def run(self) -> None:
        try:
            self.connect()
            self.greet()
            while self.alive:
                self.think()
                time.sleep(0.01)
        except (ConnectionError, OSError) as error:
            print("WIWI connection error:", error)
        finally:
            if self.reader:
                self.reader.close()
            if self.sock:
                self.sock.close()


def main() -> None:
    parser = argparse.ArgumentParser(description="WIWI - The Hungry Social Bot")
    parser.add_argument("-n", "--team", required=True)
    parser.add_argument("-p", "--port", type=int, default=4040)
    parser.add_argument("-H", "--host", default="localhost")
    args = parser.parse_args()
    Wiwi(args.host, args.port, args.team).run()


if __name__ == "__main__":
    main()
