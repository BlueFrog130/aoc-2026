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
| day1 | Part1 | 30.64 µs | 16 | 1 |
| day1 | Part2 | 31.32 µs | 16 | 1 |
| day2 | Part1 | 4.13 µs | 4 | 1 |
| day2 | Part2 | 53.30 µs | 4100 | 2 |
| day2 | Part1Opt | 1.79 µs | 4 | 1 |
| day2 | Part2Opt | 965.1 ns | 4 | 1 |

<sub>GitHub Actions `ubuntu-latest` · AMD EPYC 7763 64-Core Processor · go1.27.4 · median of 6 runs · [`57b737f`](https://github.com/BlueFrog130/aoc-2026/commit/57b737f1d4aed6d5b3de980fc30eff2f5192b771) · 2026-12-07</sub>
<!-- bench:end -->
