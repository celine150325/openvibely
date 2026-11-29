import unittest
from fibonacci import fib_iterative, fib_sequence, fib_generator

class TestFibonacci(unittest.TestCase):
    def test_fib_iterative(self):
        expected = [0, 1, 1, 2, 3, 5, 8, 13, 21, 34, 55]
        for i, val in enumerate(expected):
            self.assertEqual(fib_iterative(i), val)

    def test_fib_iterative_negative(self):
        with self.assertRaises(ValueError):
            fib_iterative(-1)

    def test_fib_sequence(self):
        self.assertEqual(fib_sequence(0), [])
        self.assertEqual(fib_sequence(1), [0])
        self.assertEqual(fib_sequence(5), [0, 1, 1, 2, 3])
        self.assertEqual(fib_sequence(8), [0, 1, 1, 2, 3, 5, 8, 13])

    def test_fib_generator(self):
        self.assertEqual(list(fib_generator(6)), [0, 1, 1, 2, 3, 5])
        self.assertEqual(list(fib_generator(0)), [])

if __name__ == "__main__":
    unittest.main()
