# advent-of-code

I use AI coding agents to teach me solving problems at https://adventofcode.com/

## Project structure

Each year has its own folder, and each puzzle lives in its own `dayN_<name>` package.

```
.
├── aoc2025/
│   ├── docs/                          # practices used for 2025
│   ├── input.go                       # shared ReadLines helper
│   ├── day1_secret_entrance/          # solution, tests, problem, walkthrough, input
│   ├── day2_gift_shop/
│   ├── ...
│   └── day12_christmas_tree_farm/
├── aoc2026/
│   └── day1_dusty_shed/
├── AGENTS.md                          # agent guide used for every year
├── main.go
└── README.md
```

## Run tests

```bash
go test ./...
```

## Execute the main program

```bash
go run main.go
```

To run a puzzle, uncomment its import and its lines in `main.go`. The input file paths are relative to the repository root, for example `aoc2025/day12_christmas_tree_farm/christmas_tree_farm.txt`.
