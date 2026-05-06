# Go Concurrency Curriculum

A hands-on, runnable curriculum for learning Go concurrency patterns one lesson at a time. Read, run, fill in TODOs, make tests pass, peek at the solution.

## How to use a lesson

```
NN-pattern-name/
├── README.md          ← what + why + when + pitfalls
├── example/           ← runnable demo: read, then `go run ./NN-name/example`
├── exercise/          ← fill in TODOs, then `go test ./NN-name/exercise/...`
└── solution/          ← reference impl — only after you finish
```

Loop:

1. Read the lesson `README.md` (5 min)
2. `go run ./NN-name/example` — observe behavior, tweak, re-run
3. Open `exercise/exercise.go`, implement the `// TODO`
4. `go test ./NN-name/exercise/...` until green
5. Diff your code against `solution/`
6. Next lesson

Always run tests with the race detector for concurrency work:

```bash
go test -race ./...
```

## Phase 1 — Foundations (scaffolded ✅)

| # | Lesson | Pattern |
|---|--------|---------|
| 01 | [goroutines](./01-goroutines) | `go` keyword, sync.WaitGroup |
| 02 | [channels-unbuffered](./02-channels-unbuffered) | synchronous handoff |
| 03 | [channels-buffered](./03-channels-buffered) | queue / decoupling |
| 04 | [select](./04-select) | multi-channel wait |
| 05 | [context-cancellation](./05-context-cancellation) | context.Context, cancel propagation |

## Phase 2 — Dataflow (planned)

generator · pipeline · fan-out · fan-in · tee · bridge

## Phase 3 — Coordination (planned)

waitgroup · mutex · rwmutex · once · atomic · worker-pool · semaphore

## Phase 4 — Advanced (planned)

errgroup · singleflight · future · heartbeat · or-channel

## Phase 5 — Resilience (planned)

timeout · rate-limiter · circuit-breaker · actor-monitor · confinement

When you finish Phase 1, ask Claude to scaffold Phase 2.
