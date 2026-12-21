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
| day1 | Part1 | 30.78 µs | 16 | 1 |
| day1 | Part2 | 31.29 µs | 16 | 1 |
| day2 | Part1 | 4.11 µs | 4 | 1 |
| day2 | Part2 | 53.94 µs | 4100 | 2 |
| day2 | Part1Opt | 1.79 µs | 4 | 1 |
| day2 | Part2Opt | 966.8 ns | 4 | 1 |
| day3 | Part1 | 221.62 µs | 26067 | 144 |
| day3 | Part2 | 13.02 ms | 26068 | 144 |
| day4 | Part1 | 185.66 µs | 65540 | 2 |
| day4 | Part2 | 2.68 ms | 5910568 | 1623 |

<sub>GitHub Actions `ubuntu-latest` · AMD EPYC 7763 64-Core Processor · go1.27.4 · median of 6 runs · [`d4cfb36`](https://github.com/BlueFrog130/aoc-2026/commit/d4cfb364a2ee79337e3ef6b88039d50795d476c2) · 2026-12-21</sub>
<!-- bench:end -->
