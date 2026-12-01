# Advent Of Code 2026

My submissions to [Advent of Code 2026](https://adventofcode.com/2026).

Objectives:
- Get familiar with Go
- Stop vibe-slopping everything and rotting my brain
- That's pretty much it

I might not even do the harder levels tbh

## Usage

Requires Go 1.25+ and [golangci-lint](https://golangci-lint.run/) v2.

```sh
make new DAY=01    # scaffold day01/ from template/
make run DAY=01    # run day01 against day01/input.txt
make test DAY=01   # test one day (omit DAY to test everything)
make lint          # lint (accepts DAY too)
make fmt           # format with gofumpt + goimports
```

Puzzle inputs go in `dayXX/input.txt` and are git-ignored, as [requested by AoC](https://adventofcode.com/about). Shared parsing helpers live in `internal/aoc`.
