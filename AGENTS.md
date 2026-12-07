# Notes for AI assistants

This is my Advent of Code repo. I'm solving the puzzles myself and use AI
help for explanations, debugging and the occasional hard piece.

## How to answer

- **Answer in plain English or pseudo code.** Explain the idea, the bug or
  the approach. Don't paste working Go code into your answer.
- **Only write working Go code when I explicitly ask for it**, for example
  "write it", "make the changes" or "implement this". A question like "how
  would I do X?" or "what's wrong with this?" is not a request for code.
- **Don't change files unless asked.** If I ask you to explain something,
  explain it and leave the code alone.

## Where generated Go code goes

- Put any significant Go code you write in the `claudeassist` package
  (`claudeassist/`), not in the `dayN.go` files. Have the day's file call it.
- `claudeassist` can't import `main`. Give it its own types and helpers (for
  example `claudeassist.Point`) and convert at the call site.
- Comment generated code so I can read it later and understand why it works,
  not only what it does.
- Small fixes to my own code (a line or two) can go straight into the day's
  file when I've asked for the change.

## Repo basics

- Run a day: `go run . <day> <part>`. It reads `inputs/day<day>`.
- Test: `go test ./...`. Real-input tests skip when the input file is missing,
  and `inputs/` is git-ignored, so never commit puzzle inputs.
- Run `gofmt` and `go vet ./...` before saying something is done.
- Don't commit, push or open pull requests unless I ask.
