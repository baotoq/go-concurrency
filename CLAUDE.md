# CLAUDE.md

Context for Claude Code sessions in this repo.

## What this is

A hands-on Go concurrency curriculum. The user works through one lesson at a time: read the lesson README, run the example, fill in `// TODO` in `exercise/exercise.go`, make `exercise_test.go` pass, then diff against `solution/`.

## Status

- ✅ Phase 1 — Foundations (lessons 01-05): scaffolded
- ⏳ Phase 2 — Dataflow (06-11): not yet scaffolded
- ⏳ Phase 3 — Coordination (12-18)
- ⏳ Phase 4 — Advanced (19-23)
- ⏳ Phase 5 — Resilience (24-28)

When the user finishes Phase 1 and asks to continue, scaffold Phase 2 next using the conventions below. Patterns for each phase are listed in the root `README.md`.

## Conventions for every lesson

Layout:

```
NN-pattern-name/
├── README.md          # what / why / when / pitfalls / how to run
├── example/main.go    # package main — runnable, prints something interesting
├── exercise/
│   ├── exercise.go    # package exercise — function skeleton with // TODO
│   └── exercise_test.go
└── solution/solution.go  # package solution — reference impl
```

Rules:

- **Stdlib only.** No testify, no third-party deps. Keep `go.mod` clean.
- **AAA test layout** with comment markers `// Arrange`, `// Act`, `// Assert`.
- **Exercise stubs must compile.** If the function returns a channel, return a closed channel from the stub so tests fail with a clear assertion (not a deadlock timeout).
- **Solutions are minimal and idiomatic.** Don't over-engineer.
- **Each lesson README** has these H2s: `## What`, `## Why`, `## When to use`, `## Pitfalls`, `## Run it`, `## Exercise`.

## Module

Single module at root: `github.com/baotoq/go-concurrency`, one `go.mod`. Packages are scoped per folder; folder name → package name (e.g. `01-goroutines/exercise/` → `package exercise`).

## Commands

```bash
go run ./NN-name/example
go test ./NN-name/exercise/...
go test -race ./...
```

## When the user asks to continue

- Mid-Phase-1: nudge them through the current exercise; don't skip ahead.
- Phase 1 done: scaffold Phase 2 (lessons 06-11) following the conventions above. Pattern list is in root `README.md`.
- Don't refactor existing lessons unless asked.
