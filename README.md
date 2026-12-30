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
| day1 | Part1 | 28.39 µs | 16 | 1 |
| day1 | Part2 | 29.26 µs | 16 | 1 |
| day2 | Part1 | 4.14 µs | 4 | 1 |
| day2 | Part2 | 57.84 µs | 4100 | 2 |
| day2 | Part1Opt | 1.97 µs | 4 | 1 |
| day2 | Part2Opt | 918.6 ns | 4 | 1 |
| day3 | Part1 | 224.11 µs | 26067 | 144 |
| day3 | Part2 | 19.71 ms | 26068 | 144 |
| day4 | Part1 | 225.21 µs | 65540 | 2 |
| day4 | Part2 | 2.53 ms | 5910575 | 1623 |
| day5 | Part1 | 13.81 µs | 4829 | 12 |
| day5 | Part2 | 1.9 ns | 0 | 0 |

<sub>GitHub Actions `ubuntu-latest` · Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz · go1.27.4 · median of 6 runs · [`7aa841d`](https://github.com/BlueFrog130/aoc-2026/commit/7aa841dd218a48cec6e57c0736e9785ce5555f93) · 2026-12-30</sub>
<!-- bench:end -->
