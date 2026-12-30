# Day 5

## Part 1

My initial approach was brute force. Each button gets parsed into a command with an optional `x` and `y`, then 3 nested loops try every combination of up to 3 button presses starting from 0. Every number along the way goes into a set, so duplicates only get counted once in the sum.

With $b$ buttons this is $O(b^3)$. There are only 9 buttons, so that's just $9 + 81 + 729 = 819$ presses.

## Part 2

Nesting loops doesn't work here since there's no longer a fixed number of presses. Instead, this can be treated as a graph, where each number is a node and each button press is an edge to another number. The answer is then the sum of every node that can be reached from 0.

This is a breadth-first search using a queue:
1. Start with 0 in the queue and in the `seen` set
2. Take the next number off the queue and press every button on it
3. Skip any result that is over 4 digits or has already been seen
4. Add anything new to both the queue and `seen`

Once the queue is empty, `seen` has every reachable number, so all that's left is to sum it up.

The nice part is that each number only gets expanded once, no matter how many ways there are to get to it. With $n$ possible numbers (10,000 at most) this is $O(n \cdot b)$.
