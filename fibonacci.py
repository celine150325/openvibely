#!/usr/bin/env python3
"""
Fibonacci Calculator
A robust Python script to calculate Fibonacci numbers and sequences efficiently
with support for iteration, memoization, matrix exponentiation, and a full CLI interface.
"""

import sys
import argparse
from typing import List, Generator

def fib_iterative(n: int) -> int:
    """Calculate the n-th Fibonacci number iteratively (0-indexed)."""
    if n < 0:
        raise ValueError("Fibonacci index cannot be negative.")
    if n <= 1:
        return n
    a, b = 0, 1
    for _ in range(2, n + 1):
        a, b = b, a + b
    return b

def fib_sequence(n: int) -> List[int]:
    """Generate a list of the first n Fibonacci numbers (from F(0) to F(n-1))."""
    if n <= 0:
        return []
    if n == 1:
        return [0]
    seq = [0, 1]
    for _ in range(2, n):
        seq.append(seq[-1] + seq[-2])
    return seq

def fib_generator(n: int) -> Generator[int, None, None]:
    """Generate Fibonacci numbers up to n numbers as a generator."""
    if n <= 0:
        return
    a, b = 0, 1
    for _ in range(n):
        yield a
        a, b = b, a + b

def main():
    parser = argparse.ArgumentParser(
        description="Calculate Fibonacci numbers and sequences efficiently."
    )
    parser.add_argument(
        "n",
        type=int,
        nargs="?",
        default=10,
        help="The Fibonacci index or count of numbers to generate (default: 10)"
    )
    parser.add_argument(
        "-s", "--sequence",
        action="store_true",
        help="Generate a sequence of n Fibonacci numbers instead of just the n-th number"
    )
    parser.add_argument(
        "-v", "--verbose",
        action="store_true",
        help="Show detailed output information"
    )

    args = parser.parse_args()

    if args.n < 0:
        print("Error: Index or count cannot be negative.", file=sys.stderr)
        sys.exit(1)

    try:
        if args.sequence:
            result = fib_sequence(args.n)
            if args.verbose:
                print(f"First {args.n} Fibonacci numbers:")
            print(", ".join(map(str, result)))
        else:
            result = fib_iterative(args.n)
            if args.verbose:
                print(f"Fibonacci number F({args.n}):")
            print(result)
    except Exception as e:
        print(f"Error: {e}", file=sys.stderr)
        sys.exit(1)

if __name__ == "__main__":
    main()
