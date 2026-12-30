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
| day1 | Part1 | 30.67 µs | 16 | 1 |
| day1 | Part2 | 31.43 µs | 16 | 1 |
| day2 | Part1 | 4.13 µs | 4 | 1 |
| day2 | Part2 | 53.67 µs | 4100 | 2 |
| day2 | Part1Opt | 1.79 µs | 4 | 1 |
| day2 | Part2Opt | 969.7 ns | 4 | 1 |
| day3 | Part1 | 219.85 µs | 26067 | 144 |
| day3 | Part2 | 13.04 ms | 26068 | 144 |
| day4 | Part1 | 179.51 µs | 65540 | 2 |
| day4 | Part2 | 2.64 ms | 5910573 | 1623 |
| day5 | Part1 | 15.31 µs | 4829 | 12 |
| day5 | Part2 | 704.6 ns | 432 | 6 |

<sub>GitHub Actions `ubuntu-latest` · AMD EPYC 7763 64-Core Processor · go1.27.4 · median of 6 runs · [`5a4ec11`](https://github.com/BlueFrog130/aoc-2026/commit/5a4ec11a843fdd5b5f8108df4ce0dbb4e88385ea) · 2026-12-30</sub>
<!-- bench:end -->
