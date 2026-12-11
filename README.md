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
| day1 | Part1 | 16.87 µs | 16 | 1 |
| day1 | Part2 | 16.62 µs | 16 | 1 |
| day2 | Part1 | 1.79 µs | 4 | 1 |
| day2 | Part2 | 29.17 µs | 4100 | 2 |
| day2 | Part1Opt | 1.19 µs | 4 | 1 |
| day2 | Part2Opt | 557.1 ns | 4 | 1 |
| day3 | Part1 | 69.80 µs | 26067 | 144 |
| day3 | Part2 | 7.89 ms | 26068 | 144 |

<sub>GitHub Actions `ubuntu-latest` · AMD EPYC 9V45 96-Core Processor · go1.27.4 · median of 6 runs · [`4c5e397`](https://github.com/BlueFrog130/aoc-2026/commit/4c5e397758ec42d39d12994fc700f2dfe3a03a17) · 2026-12-11</sub>
<!-- bench:end -->
