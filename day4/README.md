# Day 4

## Part 1

For each line we're looking for the smallest period $p$ that the pattern could repeat at, where `?` is a wildcard that matches anything.

The approach is to just try every $p$ starting from 1 and bucket each character by $i \bmod p$:
1. Skip any `?`
2. If the bucket is empty, fill it with the character
3. If the bucket already has a different character, $p$ doesn't work, move on to the next one

The first $p$ that makes it through the whole line is the smallest period, and that gets added to the sum. Worst case $p$ ends up being the length of the line, which always works.

This is $O(n^2)$ per line, but the lines are short so it's plenty fast.

## Part 2

Same idea as part 1, except the whole input is treated as one long string. I strip out the `\r` and `\n` characters first so the line breaks don't throw off the indexes, then run the same bucket check over the whole thing.

This is $O(n^2)$ again, but now $n$ is the whole input so it's a bit slower.
