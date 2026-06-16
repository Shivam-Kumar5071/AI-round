# techSpec — In-Memory Feature Flag Store

> Scope of THIS task: build **only the flag store** (storage + retrieval). No flag
> *evaluation* logic (no rollout %, no targeting rules, no context-based resolution).

## 1. Problem restatement
Provide an in-memory store for feature flags. A flag is a named, typed, toggleable
definition that carries a default value. The store must let callers register/overwrite a
flag (`Set`) and fetch one by id (`Get`), and must be safe for concurrent use.

## 2. Assumptions & open questions
- **`Set` is an upsert** — same id overwrites the existing flag (no duplicate error).
  *(Open question: should a second `Set` on an existing id error instead? Defaulting to upsert.)*
- **Validation on `Set`**: id must be non-empty; `Type` must be one of the three known
  enum values. Invalid input is rejected with a sentinel error — nothing partial is stored.
- **`DefaultValue` must match `Type`** (Boolean→`bool`, String→`string`, Integer→`int`).
  This is a *store invariant*, not evaluation logic, so it stays in scope. A `nil`
  `DefaultValue` is rejected. *(Flag this assumption — easy to drop if you'd rather not validate.)*
- **Constructor required**: a nil map panics on write, so the store is created via
  `NewFlagStore()`. The zero value is intentionally **not** usable (documented).
- **Tests use testify `assert`** as you requested. `testify` is not yet in `go.mod`, so the
  implementation step will add it (`go get github.com/stretchr/testify`). Tests are
  *unconditional* assertions (no `if`-guarded checks).

## 3. Entities
| Entity | Responsibility | Owns | Does NOT own |
|--------|----------------|------|--------------|
| `FlagType` | String enum of allowed value kinds | its 3 constants + validity check | values themselves |
| `Flag` | One flag definition (data) | ID, Name, Type, DefaultValue, Enabled | storage, locking |
| `FlagStore` | Concurrency-safe storage of flags by id | map + RWMutex | evaluation, targeting |

## 4. Public interface
```go
package flagstore

// FlagType is a string enum of the kinds of value a flag carries.
type FlagType string

const (
    Boolean FlagType = "boolean"
    String  FlagType = "string"
    Integer FlagType = "integer"
)

// Flag is a single feature-flag definition (pure data; no behavior).
type Flag struct {
    ID           string
    Name         string
    Type         FlagType
    DefaultValue any
    Enabled      bool
}

// FlagStore is a concurrency-safe in-memory store of flags keyed by ID.
type FlagStore struct {
    mu    sync.RWMutex      // guards flags
    flags map[string]Flag
}

func NewFlagStore() *FlagStore          // creates the store with an initialized map
func (s *FlagStore) Set(flag Flag) error
func (s *FlagStore) Get(id string) (Flag, error)

// Sentinel errors (compared with errors.Is):
var ErrEmptyID      = errors.New("flag id must not be empty")
var ErrInvalidType  = errors.New("flag type is not a known FlagType")
var ErrTypeMismatch = errors.New("default value does not match flag type")
var ErrNotFound     = errors.New("flag not found")
```

## 5. Invariants
- Every flag stored has a non-empty `ID` and a valid `Type`.
- A stored flag's `DefaultValue` is non-nil and matches its `Type`.
- `flags[id].ID == id` for every entry (the map key equals the flag's own id).
- The map is never nil after `NewFlagStore` (no write-to-nil-map panic).

## 6. Behavior matrix (→ becomes the test list)
| # | State / Input | Action | Expected result | Subtest name |
|---|---------------|--------|-----------------|--------------|
| 1 | empty store, valid bool flag | `Set` | nil error; stored | `Set_ValidBoolean_Stored` |
| 2 | valid string flag | `Set` | nil error; stored | `Set_ValidString_Stored` |
| 3 | valid integer flag | `Set` | nil error; stored | `Set_ValidInteger_Stored` |
| 4 | existing id, new value | `Set` again | nil error; value overwritten | `Set_ExistingID_Overwrites` |
| 5 | flag with empty id | `Set` | `ErrEmptyID`; not stored | `Set_EmptyID_ReturnsError` |
| 6 | flag with unknown type | `Set` | `ErrInvalidType` | `Set_UnknownType_ReturnsError` |
| 7 | type=Boolean, value="x" | `Set` | `ErrTypeMismatch` | `Set_BooleanWithStringValue_ReturnsError` |
| 8 | type=Integer, nil value | `Set` | `ErrTypeMismatch` | `Set_NilValue_ReturnsError` |
| 9 | store has flag "a" | `Get("a")` | the flag, nil error | `Get_Existing_ReturnsFlag` |
| 10 | empty store | `Get("x")` | zero Flag, `ErrNotFound` | `Get_Missing_ReturnsNotFound` |
| 11 | N goroutines Set/Get distinct + same ids | concurrent | no race, no panic, consistent reads | `Concurrent_SetGet_NoRace` |

## 7. Concurrency model
- **Shared state**: the `flags` map.
- **Strategy**: single `sync.RWMutex` per store. `Set` takes the write lock; `Get` takes the
  read lock. Both `defer` their unlock immediately after locking. Lock held for the shortest
  scope (map op only).
- **Guarantees**: `Set` and `Get` are individually atomic w.r.t. the map. `Flag` is a value
  type copied in/out of the map, so callers cannot mutate stored state through a returned
  `Flag`. Proven by a `-race` stress test (matrix #11).

## 8. Non-goals
- No flag **evaluation** (rollout %, user/segment targeting, context resolution).
- No `Delete`, `List`, or `Update`-by-field — only `Set` and `Get` this round.
- No persistence, no TTL/expiry, no event hooks, no `Clock`.

## 9. Test plan
- [ ] happy path — Set+Get round-trip for each of the 3 types (matrix 1–3, 9)
- [ ] overwrite semantics (matrix 4)
- [ ] negative — empty id (5), unknown type (6)
- [ ] error paths — type mismatch (7), nil value (8); compared via `errors.Is`
- [ ] not-found path (10)
- [ ] concurrency / stress under `-race` (11)

## 10. Definition of Done
- [ ] `internal/flagstore/flagstore.go` + `flagstore_test.go`; `main.go` wires a tiny demo.
- [ ] Every exported type/func has a one-line Go doc comment; the *why* commented inline.
- [ ] Table-driven tests, unconditional `assert`/`require` — both happy and negative cases.
- [ ] `go build ./...`, `go vet ./...`, `gofmt -l .` (empty), `go test -race ./...` all green.
- [ ] Diff read line by line; real test output pasted before declaring done.
- [ ] Delete `techSpec.md` after the round.
```

---

# Part 2 — FlagService (service layer over FlagStore)

> Builds on Part 1 (the store, already green). Adds a thin service layer callers use
> instead of touching the store directly. Still no targeting/rollout logic — `Evaluate`
> just returns a flag's default value.

## Task points (verbatim, the base we build on)
1. Create `FlagService` struct holding `flagstore.FlagStore`; `NewFlagService()` constructor
   calling `flagstore.FlagStore`.
2. `Set`/`Get` — run directly with the store.
3. `Evaluate(flagName, userId string)` — Get flag → if not found? return error; else return
   the default value.
4. Update `main.go` to use `FlagService` only.

## P2.1 Assumptions & open questions
- **`flagName` in `Evaluate` is the flag ID** (the store's key). There is no separate name
  index, so `Evaluate` resolves by ID via `store.Get`. (`Flag.Name` is a display field.)
- **`userId` is currently unused** — accepted now so the signature stays stable for future
  targeting; this round ignores it. Documented inline in code.
- **`Evaluate` ignores `Enabled`** this round — returns `DefaultValue` regardless. (Open
  question: should a disabled flag evaluate differently? Out of scope until evaluate logic.)
- **Not-found propagates**: `Evaluate` returns `flagstore.ErrNotFound` (wrapped with context)
  so callers can still match via `errors.Is(err, flagstore.ErrNotFound)`.
- `FlagService` holds a `*flagstore.FlagStore` (pointer — the store has a mutex, never copy it).

## P2.2 Entities
| Entity | Responsibility | Owns | Does NOT own |
|--------|----------------|------|--------------|
| `FlagService` | Application-facing API over the store | a `*FlagStore` | locking, map, validation |
| `flagstore.FlagStore` | Concurrency-safe storage (Part 1) | map + RWMutex | evaluation |

## P2.3 Public interface
```go
package flagservice

import "airound/internal/flagstore"

// FlagService is the application-facing API over a FlagStore.
type FlagService struct {
    store *flagstore.FlagStore
}

func NewFlagService() *FlagService                            // builds an empty store internally

func (s *FlagService) Set(flag flagstore.Flag) error          // delegates to store.Set
func (s *FlagService) Get(id string) (flagstore.Flag, error)  // delegates to store.Get

// Evaluate resolves flagName (the flag ID) and returns its default value.
// userId is reserved for future targeting and is ignored this round.
func (s *FlagService) Evaluate(flagName, userId string) (any, error)
```
No new sentinel errors — reuse `flagstore.ErrNotFound`, `ErrEmptyID`, etc. via delegation.

## P2.4 Invariants
- `FlagService.store` is never nil after `NewFlagService`.
- `Set`/`Get` behave identically to the store's methods (pure delegation, no extra state).
- `Evaluate(id, _)` returns `(flag.DefaultValue, nil)` iff `Get(id)` succeeds; otherwise
  `(nil, err)` where `errors.Is(err, flagstore.ErrNotFound)` holds for a missing flag.

## P2.5 Behavior matrix (→ becomes the test list)
| # | State / Input | Action | Expected result | Subtest name |
|---|---------------|--------|-----------------|--------------|
| 1 | empty service, valid flag | `Set` | nil error; retrievable via `Get` | `Set_Valid_DelegatesToStore` |
| 2 | invalid flag (empty id) | `Set` | `flagstore.ErrEmptyID` | `Set_Invalid_PropagatesError` |
| 3 | flag "a" stored | `Get("a")` | the flag, nil error | `Get_Existing_ReturnsFlag` |
| 4 | empty service | `Get("x")` | zero Flag, `ErrNotFound` | `Get_Missing_ReturnsNotFound` |
| 5 | bool flag default=true | `Evaluate(id,"u1")` | `true`, nil error | `Evaluate_Boolean_ReturnsDefault` |
| 6 | string flag default="v" | `Evaluate(id,"u1")` | `"v"`, nil error | `Evaluate_String_ReturnsDefault` |
| 7 | int flag default=7 | `Evaluate(id,"u1")` | `7`, nil error | `Evaluate_Integer_ReturnsDefault` |
| 8 | empty service | `Evaluate("missing","u")` | nil value, `ErrNotFound` | `Evaluate_Missing_ReturnsNotFound` |
| 9 | flag stored, empty userId | `Evaluate(id,"")` | default value, nil error | `Evaluate_EmptyUserID_StillReturnsDefault` |

## P2.6 Concurrency model
- No new shared state. `FlagService` is stateless beyond its `*FlagStore`; all locking lives
  in the store (already proven under `-race`). No new locks or race tests needed — delegation
  is safe by construction.

## P2.7 Non-goals
- No targeting/segmentation/rollout %, no per-user variation (`userId` ignored).
- No `Enabled`-based short-circuit in `Evaluate`. No `Delete`/`List`. No persistence.

## P2.8 Test plan
- [ ] `Set`/`Get` delegation — happy + error propagation (matrix 1–4)
- [ ] `Evaluate` returns default for each of the 3 types (5–7)
- [ ] `Evaluate` not-found path via `errors.Is(err, flagstore.ErrNotFound)` (8)
- [ ] `Evaluate` ignores `userId` (9)
- Table-driven, unconditional `assert`/`require`. (Store concurrency already covered in Part 1.)

## P2.9 Definition of Done
- [ ] `internal/flagservice/flagservice.go` + `flagservice_test.go`.
- [ ] `main.go` uses **only** `FlagService` (no direct `flagstore.NewFlagStore`).
- [ ] Every exported type/func has a one-line Go doc comment; `userId`-unused note inline.
- [ ] `go build ./...`, `go vet ./...`, `gofmt -l .` (empty), `go test -race ./...` all green.
- [ ] Diff read line by line; real test output pasted.
