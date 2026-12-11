# Day 2

## Part 1

### Attempt 1

This first part was fairly straightforward, my first attempt was a brute-force algorithm that iterated over an `roygbv` track. This is the slow approach, although still $O(n)$.

### Attempt 2

The second pass is a bit more elegant, using math to determine the distance rather than brute force.

## Part 2

### Attempt 1

The first attempt uses a very similar algorithm as part 1's attempt 1, but sorts the input first in the order that will produce the longest sequence. This is one instance where I leverage a built-in golang function `slices.SortFunc`.

### Attempt 2

The second pass is much cleaner, more akin to day 1's solution. The input is indexed into a 256 length array (ASCII chars). Something neat of note in go is how you can index arrays with `rune` vars, for example I am initializing the counts array with the following statement:

```go
counts := [256]int{'r': 0, 'o': 0, 'y': 0, 'g': 0, 'b': 0, 'v': 0}
```

Although this is unnecessary, since everything initializes to 0 anyways, I thought it was interesting.

This part can be represented by the following:

Let $c_k$ be how many times color $k$ appears in the input, for $k \in T = \{r, o, y, g, b, v\}$. Then:

$$
D = 1 + \sum_{k \in T} \left(6c_k - 1\right)
$$
