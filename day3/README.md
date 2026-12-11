# Day 3

## Part 1

This day was the most interesting thus far. The first part was pretty straightforward. Every time a tree is encountered, we look ahead to every other tree in the same row, then checking the other 2 corners at the same distance.

This is a fairly slow implementation at $O(n^3)$

## Part 2

I struggled a bit with this part at first. I tried a few ways of tracing the rotated square and mapping tree locations to other trees, but I was barking up the wrong tree with that approach (lol).

What I settled on essentially taking a tree at any point and comparing against every other point in the grid.

A square is fully determined by one corner $P = (x, y)$ and a side vector $\vec{v} = (dx, dy)$. Rotating $\vec{v}$ by 90° gives the other three corners:

| Corner | Position |
|---|---|
| $P$ (start) | $(x,\ y)$ |
| $R$ | $(x + dx,\ y + dy)$ |
| $B$ | $(x + dx - dy,\ y + dy + dx)$ |
| $L$ | $(x - dy,\ y + dx)$ |

### Steps

1. Parse the grid into a 2D array, where `1` means a tree.
2. For each tree $P$:
   - For every $dx \ge 1$ and $dy \ge 0$ that keeps $R$ inside the grid:
     - If $R$, $B$ and $L$ are all trees, count a square.

This is a pretty slow approach at $O(n^4)$