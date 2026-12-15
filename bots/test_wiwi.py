import unittest

from wiwi import Wiwi


class WiwiVisionTests(unittest.TestCase):
    def test_find_food_on_current_tile(self):
        self.assertEqual(Wiwi.find_food([["food"], [], []]), (0, 0))

    def test_find_food_returns_depth_and_lateral_offset(self):
        tiles = Wiwi.parse_tiles("{, , , , , food, }")
        self.assertEqual(Wiwi.find_food(tiles), (2, -1))

    def test_find_food_handles_view_shorter_than_next_row(self):
        self.assertIsNone(Wiwi.find_food([[], [], []]))

    def test_parse_tiles_rejects_non_view_responses(self):
        self.assertEqual(Wiwi.parse_tiles("ko"), [])


if __name__ == "__main__":
    unittest.main()
