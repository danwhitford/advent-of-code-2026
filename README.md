# Advent of Code 2026

My Go solutions for Advent of Code 2026 (12 days).

## Running

Put your puzzle input for day N in `inputs/dayN`. The `inputs/` folder is
git-ignored, because puzzle inputs shouldn't be shared.

```sh
go run . 7 1      # day 7, part 1
go run . 7 2      # day 7, part 2
go test ./...     # all tests
```

Tests that need a real input are skipped when the file isn't there, so CI
only runs the example-based tests.

## Layout

| Path | What it is |
|---|---|
| `main.go` | Reads `inputs/dayN` and runs `DayNPartM` from the `days` table. |
| `dayN.go`, `dayN_test.go` | Solutions and tests, one pair per day. |
| `day.go.tmpl`, `day_test.go.tmpl`, `gen.go` | `go generate` uses these to create the day files. It never overwrites an existing file. |
| `claudeassist/` | Larger pieces of AI-generated code (see below). |
| `AGENTS.md` | Rules for AI coding assistants working in this repo. |

## AI-generated code: `claudeassist`

The solutions are mine. When an AI assistant writes a significant piece of
working Go code, it goes in the `claudeassist` package so it stays separate
from my code. The day's file then calls it.

What's in there now:

- **`SolveDay7`** (`claudeassist/day7.go`) is the day 7 part 2 solver.
  Following links one name at a time can't place `X`, because some names
  depend on each other in loops. Instead each line becomes a linear equation,
  applied separately to x and to y:

  | Line | Equation |
  |---|---|
  | `N is at a,b` | N = (a, b) |
  | `N is +dx,+dy from S` | N − S = (dx, dy) |
  | `N is between L and R` | 2N − L − R = 0 |

  All of them are solved together with exact Gaussian elimination
  (`math/big.Rat`). There are more names than equations, so only some names
  get a single value. `X` is one of them. Midpoints that land on a half are
  rounded the same way as part 1's integer `/ 2`. In the real input only three
  names do that, and nothing else depends on them.

- **`FilterByCorners`** (`claudeassist/day6.go`) is day 6 part 2's filter,
  which narrows the candidate positions down using the grid's corners. On a
  grid, the distance from a corner rises by one per step along either axis.
  So for the right position, one choice of signs makes the distance
  differences from each corner match the position differences for every known
  node.

Both use `claudeassist.Point{X, Y}`, so day 6 converts its own `point` values
before calling it. The package can't import `main`, so it has its own copy of
the BFS helper.

Day 7 part 1 still uses my recursive `eval` in `day7.go`. It now tries each
of a name's expressions in turn and keeps track of the names on the current
path, so the reverse links from `+/-` lines can't make it loop forever.
