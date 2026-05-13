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

## Phase 2 — Dataflow (scaffolded ✅)

| # | Lesson | Pattern |
|---|--------|---------|
| 06 | [generator](./06-generator) | slice → channel source |
| 07 | [pipeline](./07-pipeline) | composable `<-chan In` → `<-chan Out` stages |
| 08 | [fan-out](./08-fan-out) | N workers reading one channel |
| 09 | [fan-in](./09-fan-in) | merge many channels into one |
| 10 | [tee](./10-tee) | broadcast one channel to two consumers |
| 11 | [bridge](./11-bridge) | flatten a channel-of-channels |

## Phase 3 — Coordination (scaffolded ✅)

| # | Lesson | Pattern |
|---|--------|---------|
| 12 | [waitgroup](./12-waitgroup) | `sync.WaitGroup` — wait for N goroutines |
| 13 | [mutex](./13-mutex) | `sync.Mutex` — exclusive lock |
| 14 | [rwmutex](./14-rwmutex) | `sync.RWMutex` — many readers, one writer |
| 15 | [once](./15-once) | `sync.Once` — run-exactly-once |
| 16 | [atomic](./16-atomic) | `sync/atomic` — lock-free primitives |
| 17 | [worker-pool](./17-worker-pool) | long-lived worker pool with graceful shutdown |
| 18 | [semaphore](./18-semaphore) | bounded resource via buffered channel |

## Phase 4 — Advanced (scaffolded ✅)

| # | Lesson | Pattern |
|---|--------|---------|
| 19 | [errgroup](./19-errgroup) | wait + first error + cancel siblings |
| 20 | [singleflight](./20-singleflight) | dedupe concurrent identical calls |
| 21 | [future](./21-future) | one-shot async result handle |
| 22 | [heartbeat](./22-heartbeat) | periodic liveness signal |
| 23 | [or-channel](./23-or-channel) | combine N done-channels into one |

## Phase 5 — Resilience (scaffolded ✅)

| # | Lesson | Pattern |
|---|--------|---------|
| 24 | [timeout](./24-timeout) | bound a call's wall-clock duration |
| 25 | [rate-limiter](./25-rate-limiter) | token bucket via channel + ticker |
| 26 | [circuit-breaker](./26-circuit-breaker) | closed / open / half-open with cooldown |
| 27 | [actor-monitor](./27-actor-monitor) | supervise + restart on early exit |
| 28 | [confinement](./28-confinement) | single-owner state via channel-driven event loop |
