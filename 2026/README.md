# Advent of Code 2026 (Go Solutions)

Solutions for [Advent of Code](https://adventofcode.com/) 2026 implemented in Go (might also use Python if it gets
annoying at any point lol).

## Structure & Usage

Each day resides in its own directory with a relatively consistent layout:

- `input.txt` - Real puzzle input (ignored by git)
- `test.txt` - Sample/test puzzle input (ignored by git)
- `main.go` or `main.py` - Solution implementation

### Running Solutions

Run from any day directory:

#### Go

```bash
# Run with actual puzzle input
go run .

# Run with test/sample input
go run . -test
# or shorthand
go run . -t
```

## Days

- [Day 1: Solution](./day-1/main.go)
