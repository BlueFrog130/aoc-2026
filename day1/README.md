# Day 1 Comments

## Part 1

This was a good introduction to golang. This solution works by the following:
1. Indexing all lines in the array, which each index represents the number. I found an array is much faster than a map.
2. Iterate over the counts and keep track of the top 3 numbers.
  There are 3 cases to track where $c$ is the current count as the `counts` array is iterated, and $x$, $y$, $z$ are the top 3 counts respectively.
  1. $c > x$
    Swap $y$ to $z$, then $x$ to $y$ then $c$ to $x$
  2. $x > c > y$
    Swap $y$ to $z$, then $c$ to $y$
  3. $y > c > z$
    Just swap $c$ to $z$

By the end, the top 3 numbers are stored in $O(n)$

## Part 2

This solution is very similar to part 1 with two key distinctions:
1. Need to initialize `counts[0]` to a max integer
2. Skip over any `c = 0` since those numbers don't exist