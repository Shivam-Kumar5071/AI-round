# techSpec — <task name>

> Copy to `techSpec.md` at the start of a task and fill in. This is the source of truth
> for the tests. Confirm it before writing any code (see CLAUDE.md §0–§1).

## 1. Problem restatement
<the vague prompt, in my own words>

## 2. Assumptions & open questions
- <assumption / thing I'm guessing>
- <question to clarify if asked>

## 3. Entities
| Entity | Responsibility | Owns | Does NOT own |
|--------|----------------|------|--------------|
|        |                |      |              |

## 4. Public interface
```go
// exact signatures, return types, error contract.
// Go convention: errors are the last return value; document sentinel errors.
// Example:
//   type Cache interface {
//       Get(key string) (value string, ok bool)
//       Put(key, value string)
//   }
//   var ErrNotFound = errors.New("not found")
```

## 5. Invariants
- <must always hold, e.g. size never exceeds capacity>

## 6. Behavior matrix (→ becomes the test list)
| # | State / Input | Action | Expected result | Subtest name |
|---|---------------|--------|-----------------|--------------|
| 1 | empty         | Get(k) | "", false       | Get_Empty_ReturnsMiss |

## 7. Concurrency model
- Shared state: <what>
- Strategy: <Mutex / RWMutex / channel / atomic / per-key shard>
- Guarantees: <what is and isn't atomic; goroutine exit paths; lock order>

## 8. Non-goals
- <deliberately out of scope>

## 9. Test plan
- [ ] happy path
- [ ] negative path
- [ ] boundaries
- [ ] invalid input
- [ ] error paths (errors.Is / errors.As where relevant)
- [ ] concurrency / stress under `-race` (after core is green)

## 10. Definition of Done & conventions
Carry these CLAUDE.md rules into every task — the code must survive the no-AI hands-on segment.
- [ ] **Comment for understanding** — every exported func/type has a Go doc comment (starts with
      its name; covers purpose, params, return, errors); the *why* and non-obvious *how* inline.
- [ ] **Both happy AND negative cases tested** — table-driven; no happy-path-only suites.
- [ ] **Plan → implement → test & verify** — spec confirmed before code.
- [ ] **Every diff read** line by line; real test output pasted (never claim green unrun).
- [ ] **Builds & lints clean** — `go build ./...`, `go vet ./...`, `gofmt -l .` (empty),
      and `go test -race ./...` all green (`run_go_test` / `make test`).
- [ ] **Abstractions & SOLID** applied where they earn their keep; time injected via a `Clock`.
- [ ] **Concurrency** guarded with mutex/channels + `defer Unlock`; lock order documented;
      proven by stress tests under `-race`.
