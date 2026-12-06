# Advent of Code 2026 (Go Solutions)

Solutions for [Advent of Code](https://adventofcode.com/) 2026 implemented in Go (might also use Python if it gets
annoying at any point lol).

## Structure & Usage

Each day resides in its own directory with a relatively consistent layout:

- `input.txt` - Real puzzle input (ignored by git)
- `test.txt` - Sample/test puzzle input (ignored by git)
- `main.go` or `main.py` - Solution implementation

### Running Solutions

#### Go

Run from within the day directory:

```bash
# Run with actual puzzle input
go run .

# Run with test/sample input
go run . -test
# or shorthand
go run . -t
```

#### Python

Run as a module from the repository root:

```bash
# Run with actual puzzle input
python3 -m day_01.main

# Run with test/sample input
python3 -m day_01.main -test
# or shorthand
python3 -m day_01.main -t
```

## Days

- [Day 1: Solution](./day_01)
- [Day 2: Solution](./day_02)
- [Day 3: Solution](./day_03)
- [Day 4: Solution](./day_04)
- [Day 5: Solution](./day_05)
