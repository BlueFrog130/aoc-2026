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
| Day1 | Part1 | 30.74 µs | 16 | 1 |
| Day1 | Part2 | 31.36 µs | 16 | 1 |
| day2 | Part1 | 4.12 µs | 4 | 1 |
| day2 | Part2 | 53.44 µs | 4100 | 2 |
| day2 | Part1Opt | 1.79 µs | 4 | 1 |
| day2 | Part2Opt | 968.3 ns | 4 | 1 |

<sub>GitHub Actions `ubuntu-latest` · AMD EPYC 7763 64-Core Processor · go1.27.4 · median of 6 runs · [`7d569b5`](https://github.com/BlueFrog130/aoc-2026/commit/7d569b5a475210ebda6b57a430a23b9e8ddf4597) · 2026-12-07</sub>
<!-- bench:end -->
