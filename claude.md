# CLAUDE.md — Go Machine-Coding Working Agreement

This file defines **how we work**, not **what we build**. It contains no problem-specific
solutions. It encodes process, conventions, and quality gates for a Go machine-coding session.

---

## 0. Prime Directive: Plan → Implement → Verify

The doc's standard process: analyse requirements and write a plan/spec **before** issuing
agent instructions, review **every** diff, and **run tests before declaring anything done**.

1. **PLAN / SPEC** — Write `techSpec.md` defining the problem, entities, interfaces, invariants,
   and every behavior/edge case as a checklist. Get it confirmed before any code.
2. **IMPLEMENT** — Issue scoped, architecture-aware instructions. Build incrementally against
   the spec. Nothing speculative.
3. **TEST & VERIFY** — Write comprehensive unit tests (core behavior, edge cases, then
   concurrency). Run them. Show the diff — I read every line. Not "done" until the suite is
   green and the diff is reviewed.
4. **ITERATE** — On any failure, diagnose the root cause before changing code.

Do not advance until the current step is confirmed. When in doubt, stop and ask.

> Ordering note: writing a failing test before its implementation (TDD) is a fine way to work
> and may be your personal default — but it is a **choice, not a doc requirement**. What the
> doc grades is that tests exist, are comprehensive, and are run before you declare done.

---

## 1. Before Touching Code — Write the Spec

At the start of every task, produce `techSpec.md` in the root with these sections:

- **Problem restatement** — in my own words; surface ambiguities in the vague prompt.
- **Assumptions & open questions** — list them explicitly; flag anything I'm guessing.
- **Entities** — the nouns of the domain modeled as types (what they own, what they don't).
- **Public interface** — exact function/method signatures, return types, error contract.
- **Invariants** — what must always hold (e.g., "size never exceeds capacity").
- **Behavior matrix** — every input/state → expected output, including edge cases.
- **Concurrency model** — what is shared, what is the locking/channel strategy, what guarantees.
- **Non-goals** — what we are deliberately not building.
- **Test plan** — one bullet per behavior in the matrix, mapped to a test name.

Keep the spec terse and complete. The behavior matrix is the source of truth for tests.

---

## 2. Testing (required by the doc)

The doc requires comprehensive tests that validate the specified behaviors (e.g. TTL expiry,
eviction order under concurrency, algorithmic correctness under contention) and that they are
run before anything is declared done.

- Tests encode the spec's behavior matrix — one assertion-focused case per behavior.
- Prefer **table-driven tests**: a slice of `{name, input, want}` cases driven through
  `t.Run(tc.name, ...)`. Name subtests `Subject_State_ExpectedResult`
  (e.g. `t.Run("Get_Empty_ReturnsMiss", ...)`).
- **Always cover BOTH happy-path and negative cases.** Every feature needs success tests
  (valid input → expected output) *and* negative tests (invalid input, boundaries, error
  paths, contract violations → the documented failure behavior). A suite with only happy-path
  tests is incomplete.
- Cover, in order: happy path → boundaries → invalid input → error paths → concurrency.
- You may write tests first (TDD) or alongside the implementation — either is acceptable.
  Whichever you pick, the suite must be comprehensive and green before "done."
- Never delete or weaken a test to make the suite pass. Fix the code or fix the spec.
- After core is green, add: concurrency stress tests, integration tests, and (where useful)
  property-based / fuzz tests (`func FuzzXxx(f *testing.F)`).

**Framework:** the standard library `testing` package is the default and is sufficient.
`github.com/stretchr/testify` (`assert`/`require`) is acceptable for terser assertions if
already wired into `go.mod`. Concurrency tests use real goroutines + `sync.WaitGroup`, not
mocks of the scheduler, and **must** be run under the race detector (`go test -race`).

---

## 3. Verification Gate (the "read every diff" rule)

Before declaring anything done:

- Present the **diff**, not just a summary. I will read every changed line.
- State exactly which tests were run and paste the **real** pass/fail output — never claim
  green without running.
- If a test fails, diagnose the **root cause** and explain it before changing code. Do not
  patch symptoms or loop blindly on edits.
- No "drive-by" changes: edits must be scoped to the current step of the spec.

If a generated diff includes anything not traceable to the spec, call it out and remove it.

---

## 4. Abstraction & Entity Design

- Model the domain as **entities** (clear `struct` types) with single, well-named
  responsibilities.
- Program to **interfaces**, not concrete types, wherever a strategy could vary (e.g., eviction
  policy, limiting algorithm, clock source). Keep interfaces **small** — Go favors many tiny
  interfaces over one fat one; define them at the consumer, not the producer.
- **Inject dependencies** — especially time. Never call `time.Now()` directly in logic; depend
  on a `Clock` interface (`Now() time.Time`) so time-based behavior is testable with a fake.
- Keep the exported surface minimal — **unexported (lowercase) by default**, export (uppercase)
  only what callers need. Hide internals in the package or under `internal/`.
- Separate **policy** (what to do) from **mechanism** (how to store/lock).

---

## 5. SOLID & Design Principles

Apply where they earn their keep — not ceremonially:

- **SRP** — one reason to change per type.
- **OCP** — new algorithms/policies added via new types satisfying an interface, not by editing
  an existing `switch`.
- **LSP** — every implementation honors the interface's documented contract and invariants.
- **ISP** — narrow interfaces; clients depend only on the methods they use ("accept interfaces,
  return structs").
- **DIP** — high-level logic depends on abstractions (`Clock`, `Policy`), not concretions.
- Prefer **composition over inheritance** — Go has no inheritance; embed types and satisfy
  interfaces instead.
- **YAGNI / KISS** — build only what the spec requires. No speculative generality.

---

## 6. Idiomatic Go Conventions

- **Errors are values.** Return `error` as the last result; handle every error explicitly
  (`if err != nil`). Never ignore an error with `_` unless you justify why in a comment.
  Wrap with context using `fmt.Errorf("doing X: %w", err)`; compare with `errors.Is` /
  `errors.As`. Define sentinel errors as `var ErrNotFound = errors.New("not found")`.
- **`panic` is for programmer bugs, not control flow.** Library code returns errors; it does
  not panic across API boundaries.
- **Zero values are useful** — design types so the zero value is usable where practical
  (e.g. `sync.Mutex`, `bytes.Buffer`). Avoid mandatory constructors when a zero value works.
- **`defer`** for cleanup (unlocks, `Close`, file handles) — the idiomatic RAII analogue; it
  runs on every return path including panics.
- **"Maybe a value"** → comma-ok (`v, ok := m[k]`) or a pointer that may be `nil`. Avoid
  sentinel magic numbers.
- **Enums** → typed constants with `iota` and a `String()` method:
  `type State int; const (Planned State = iota; Active; Done)`.
- **Slices/maps**: remember a `nil` slice is a valid empty slice; map iteration order is random
  — never depend on it. Pre-size with `make([]T, 0, n)` when the length is known.
- **No naked returns** in non-trivial functions; name results only when it aids documentation.
- Pass small structs by value; pass large ones or anything with a mutex **by pointer** (never
  copy a type containing a `sync.Mutex`).
- Run **`gofmt`/`goimports`** (non-negotiable formatting), **`go vet`**, and ideally
  **`golangci-lint`**. Formatting is not a matter of taste in Go.
- Keep `go.mod` tidy (`go mod tidy`); imports grouped stdlib / third-party / local.

### Comments & readability (IMPORTANT)

I must be able to read, extend, and debug this code **by hand with no AI** in the final
segment of the round. So **keep comments short** — one line where one line will do. Lean on
clear names; comment the *why*, not the *what*.

- One-line **doc comment** above each exported function/type/method, starting with the
  identifier's name (Go convention: `// IsPrime reports whether n is prime.`).
- Comment only the **non-obvious why**: an algorithm choice or a tricky expression
  (e.g. `d <= n/d` instead of `d*d` to avoid overflow) gets a brief note; self-evident code
  gets none.
- For concurrency, a short inline note on what each lock guards and the locking order — no
  prose paragraphs.
- Keep comments accurate and in sync with the code — a wrong comment is worse than none.
- Prefer clear names over explanatory comments; reach for a comment only when the name can't
  carry the meaning.

### Concurrency

- **"Share memory by communicating"** where it fits — prefer channels for ownership transfer
  and pipelines; use mutexes for guarding small pieces of shared state. Pick the simpler one
  for the job, don't mix needlessly.
- Guard shared state with `sync.Mutex` / `sync.RWMutex`; hold locks for the shortest scope and
  unlock via `defer mu.Unlock()` right after locking.
- Document the locking order to avoid deadlocks; prefer a single lock per entity when possible.
- Use `sync/atomic` only for simple counters/flags where it's provably correct.
- Per-key isolation: shard locks or use per-key state so independent keys don't contend.
- Use `sync.WaitGroup` to await goroutines; `context.Context` for cancellation/deadlines;
  never leak a goroutine (every goroutine must have a clear exit path).
- Concurrency correctness is proven by tests run under **`-race`** (stress + interleaving),
  not by inspection alone.

---

## 7. Project Layout & Build

```
.
├── claude.md               # this working agreement (permanent)
├── techSpec.template.md    # reference template (permanent)
├── techSpec.md             # written first, per task (deleted after the round)
├── go.mod                  # module definition (go mod init <module>)
├── Makefile                # thin wrappers over go test/vet
├── cmd/airound/            # entry point — package main, func main()
│   └── main.go             # wires the solution from internal/
├── internal/<name>/        # solution packages (interfaces, entities, impl)
│   ├── <name>.go           # implementation
│   └── <name>_test.go      # tests live next to the code, same package
└── pkg/<name>/             # only if a package is meant to be imported externally
```

- Go convention: **tests live beside the code** as `*_test.go` in the same package
  (white-box) or `<pkg>_test` (black-box). There is no separate `tests/` tree.
- A task is not "done" until: `go build ./...` is clean, `go vet ./...` is clean,
  `gofmt -l .` prints nothing, and `go test -race ./...` is green — and the diff is read.

**Commands** (run from the project root):

```bash
go mod init airound      # once, to create go.mod (already done for this repo)
run_go_test              # build + vet + race-tested suite — the everyday command
```

`run_go_test` is a shell alias (or `make test`) for
`go build ./... && go vet ./... && go test -race ./... ` (add `-count=1` to defeat the
test cache when you need a truly fresh run, and `-run TestName` to focus one test).

Useful extras:

```bash
gofmt -l .                         # list mis-formatted files (should print nothing)
go test -race -count=1 ./...       # fresh, race-checked full run
go test -run TestIsPrime ./...     # focus a single test
go test -fuzz=FuzzIsPrime ./...    # property/fuzz testing (after core is green)
go test -cover ./...               # coverage summary
```

---

## 8. Communication & Process Hygiene

- State the current step (Plan / Implement / Test & Verify) before each action.
- Keep prompts and changes **scoped** — one behavior at a time, mapped to the spec.
- When the requirement is vague, surface assumptions in the spec rather than guessing silently.
- Explain *why* on any non-obvious design choice (one line is enough).
- Reserve cleverness; favor code that is obvious to read by hand under time pressure.

---

## 9. Tech Spec Generation & Code Comments

When asked to generate a `techSpec.md`:

1. **Generate the spec first** with all sections (problem, entities, interface, behavior matrix, test plan).
2. **Generate the code skeleton alongside the spec** — implement the interfaces and behavior from the spec
   with **short, clear comments** in the code that explain:
   - What each type/function does (one-line doc comment).
   - Why non-obvious logic is needed (e.g., algorithm choice, boundary check, error handling).
   - What each lock guards (for concurrency).
3. **Comments are for humans reading under time pressure** — not for documentation generators.
   - Lean on clear names; comment only the *why*, not the *what*.
   - One line where one line will do. Prose only when the *why* is truly non-obvious.
   - Example: "// Step by 6 because all primes > 3 are 6k±1" — not "// increment d".
4. **Code must be readable without the AI** in the hands-on segment. Comments bridge the gap between
   the spec's intent and the code's mechanism.

---

## 10. Markdown Files — Minimize, Plan Only

- **Only create `techSpec.md`** when asked to plan/generate a spec. This is the single planning document.
- **Do not create unnecessary markdown files** (design docs, planning notes, scratch files, intermediate
  artifacts). Keep the repo clean — only `techSpec.md`, `claude.md`, and code.
- When asked to **implement**, read `claude.md` at the start to understand the working agreement and constraints.
- After a round completes, **delete `techSpec.md`** — it is per-round, not permanent.

> Reminder: the final segment of the round is **hands-on, no AI**. Every decision the agent
> makes must be one I understand well enough to extend or debug myself.
