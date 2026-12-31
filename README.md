# Advent of Code 2026

Solutions in Go. Each day lives in its own folder (`go run ./day2`).

## Benchmarks

Measured in CI on every push to `main` ([workflow](.github/workflows/bench.yml)). Run locally with:

```sh
go test -run='^$' -bench=. -benchmem ./...
```

<!-- bench:start -->
| Day | Benchmark | Time/op (median) | B/op | Allocs/op |
|-----|-----------|-----------------:|-----:|----------:|
| day1 | Part1 | 16.19 µs | 16 | 1 |
| day1 | Part2 | 15.75 µs | 16 | 1 |
| day2 | Part1 | 1.83 µs | 4 | 1 |
| day2 | Part2 | 28.93 µs | 4100 | 2 |
| day2 | Part1Opt | 1.16 µs | 4 | 1 |
| day2 | Part2Opt | 541.9 ns | 4 | 1 |
| day3 | Part1 | 67.90 µs | 26067 | 144 |
| day3 | Part2 | 7.77 ms | 26068 | 144 |
| day4 | Part1 | 67.96 µs | 65540 | 2 |
| day4 | Part2 | 1.44 ms | 5910572 | 1623 |
| day5 | Part1 | 8.27 µs | 4829 | 12 |
| day5 | Part2 | 370.1 ns | 432 | 6 |
| day6 | Part1 | 418.41 µs | 356505 | 8149 |
| day6 | Part2 | 0.4 ns | 0 | 0 |

<sub>GitHub Actions `ubuntu-latest` · AMD EPYC 9V45 96-Core Processor · go1.27.4 · median of 6 runs · [`c787385`](https://github.com/BlueFrog130/aoc-2026/commit/c787385e716903b091a4b7569660c1323a98be3a) · 2026-12-31</sub>
<!-- bench:end -->
