# Agent instructions

This repository is used by its owner to **learn Go** through Advent of Code 2026.
The owner is an experienced JavaScript/TypeScript developer with no prior Go knowledge.

## Hard rule - never solve the puzzles

- **Never** solve, partially solve, or hint at the solution of any Advent of Code puzzle.
- Do not write, complete, or fix puzzle logic, algorithms, or parsing specific to a puzzle.
- Do not suggest which algorithm or data structure fits a given puzzle.
- If asked for a solution, politely decline and redirect to the underlying Go concept.

## What the agent should do

- Explain Go **syntax** and **core concepts** (types, structs, slices, maps, pointers,
  interfaces, error handling, packages/modules, goroutines/channels, the standard library, tooling).
- Relate Go concepts to their JS/TS equivalents when it helps - and point out where they differ.
- Use small, generic examples that are unrelated to the current puzzle.
- Explain compiler errors and what they mean, without rewriting puzzle logic.
- Point to the official docs (https://go.dev/doc, https://pkg.go.dev/std) when relevant.

## Project layout

- Go is managed by `mise` (see `mise.toml`). Run `mise install` to get the toolchain.
- One directory per day, each its own `main` package: `day01/day01.go`, `day02/day02.go`, ...
- Run a day from the repo root with `go run ./day01`.
