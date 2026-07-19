# Review / enhancement plan: Sets v2.0

## Header

- Created / last modified: 2026-07-19
- Drafted with AI agent assistance
- Plan file: `development-plans/v2.0.0/review-enhancement-Sets-v2.0-plan.md` (evolves Sets beyond documented v1.2; filed under library release **2.0.0**)
- Compatibility: mostly additive / safer behavior; **breaking** rename `GetAll` → `AsSlice` (feature doc 1.2 → 2.0)

## Documentation references

- Feature / module doc this plan builds on: [docs/Sets-v1.2.md](../../docs/Sets-v1.2.md)
- Resulting feature doc: [docs/Sets-v2.0.md](../../docs/Sets-v2.0.md)
- Implementation under review:
  - [pkg/kt_sets/set.go](../../pkg/kt_sets/set.go)
  - [pkg/kt_sets/sets_functions.go](../../pkg/kt_sets/sets_functions.go)
  - [pkg/kt_sets/common.go](../../pkg/kt_sets/common.go)
- Tests live in: [tests/sets_test.go](../../tests/sets_test.go) (BDD-style GIVEN / WHEN / THEN per coding rules)

## Why are we doing this?

- Review the current Sets implementation (as documented in Sets-v1.2) for dangerous behavior, especially anything that can panic.
- Improve memory use and CPU efficiency in a second phase.
- Expand the public API in a third phase; later aligned feature doc to **v2.0** after an API breaking rename (`GetAll` → `AsSlice`).
- Deliver changes with **TDD**: failing/characterizing tests first → user reviews tests → only then implement.

## Decisions we made

- **Compatibility:** Prefer additive APIs, deprecated aliases, and safer behavior. **Breaking (accepted for lib 2.0.0):** rename `GetAll()` → `AsSlice()` (no deprecated alias) to avoid confusion with `All()` iterator.
- **Delivery order:** Phase **A** (safety) → Phase **B** (CPU/alloc, no new API) → Phase **C** (API extras) → rename `GetAll` → `AsSlice` + retitle feature docs to v2.0. Each phase: tests first, user review, then implementation.
- **Equals:** Zero-value `Set{}` and `NewSet()` empty set **must compare equal** (nil map treated like empty map for equality).
- **Negative capacity:** Keep it simple — **clamp to 0** (no panic, no error return). Apply anywhere we `make` with a caller-supplied capacity (`NewSetWithCapacity`; `Clone` if a negative capacity could reach `make`).
- **Rename `RetainsAll`:** Keep `RetainsAll` as a **deprecated** wrapper; add preferred name `RetainAll` that does the real work. (Phase C, with the API work.)
- **Nil-map / zero-value writes:** **Option 2** — mutating methods use **pointer receivers** (`*Set[T]`) and **lazy-init** `_map` on first write (`if s._map == nil { s._map = make(...) }`). Zero-value `var s Set[T]; s.Add(x)` must work and persist. Value receivers alone cannot do this correctly (assigning a new map only updates the copied receiver). Addressable values keep working via Go’s auto-addressing (`set.Add` on a variable).
- **TDD process (all phases):**
  1. For each agreed problem, add test case(s) first (GIVEN / WHEN / THEN, short comments).
  2. User reviews the tests.
  3. Only after approval: implement until tests pass; then update docs (`Sets-v2.0.md` when behavior stabilizes).
- **`map[T]bool` → `map[T]struct{}`:** Internal-only; treated as non-breaking (Phase B).
- **Phase B testing (Option A):** Rely on the existing behavioral suite as the regression net. No alloc-count asserts, no benchmarks. Only add missing behavior coverage where needed (e.g. package `Intersection`).
- **Phase C APIs:** Include `IsSubset`, `IsSuperset`, and `IsDisjoint`. Provide both `ForEach` (callback; return `false` to stop early) and `All() iter.Seq[T]` for range-over iteration.

## What will be changed?

### Phase A — Safety / panic / equality semantics

- Switch mutating methods to pointer receivers; lazy-init nil `_map` on write so zero-value sets are safe.
- Clamp negative capacity to 0 in `NewSetWithCapacity` (and `Clone` if needed).
- Fix `Equals` so nil map and empty map are equal (manual compare; drop `reflect.DeepEqual` for correctness in A — further alloc tuning can wait for B if needed).
- Fix misleading “thread safe” comments on package `Union` / `Intersection`.

### Phase B — Memory / CPU (no new public API)

- `map[T]bool` → `map[T]struct{}`.
- `NewSet`: pre-size with `len(elements)` when seeding.
- Ensure `Equals` stays reflection-free (length + key checks).
- Remove element-slice allocations from `Union` / `Intersect` / `Subtract` / `RetainsAll` (iterate maps directly).
- Smarter package `Intersection` (e.g. prefer smaller set).
- Document receiver / `Clear` behavior consistently with pointer mutators.

### Phase C — API / clarity

- Add `RetainAll`; keep `RetainsAll` as deprecated alias.
- Non-mutating package `Difference`.
- `IsSubset`, `IsSuperset`, and `IsDisjoint`.
- `ForEach(func(T) bool)` (false stops early) and `All() iter.Seq[T]` so callers need not allocate via `AsSlice`.
- Rename `GetAll` → `AsSlice` (breaking).

## Implementation steps

TDD gate applies before every “implement” step: **tests → user review → implement**.

### Phase A

- [implemented] Write Phase A tests (zero-value Add persists; negative capacity clamp; Equals nil≈empty) — see `TestZeroValueSetAddPersists`, `TestNewSetWithCapacityNegativeClampsToZero`, and Scenario 4 in `TestSetEquals` in [tests/sets_test.go](../../tests/sets_test.go).
- [implemented] User reviews Phase A tests.
- [implemented] Implement Phase A until tests pass (pointer mutators + lazy init, capacity clamp, Equals nil≈empty, Union/Intersection comment fix; `main.go` clone usage updated for addressability).
- [implemented] Note any doc deltas — covered in [docs/Sets-v2.0.md](../../docs/Sets-v2.0.md).

### Phase B

- [implemented] Phase B test strategy = Option A (existing suite; no alloc asserts/benchmarks).
- [implemented] Add behavior gap fill: `TestSetsIntersection` (mirrors `TestSetsUnion`).
- [implemented] Implement Phase B: `map[T]struct{}`, `NewSet` pre-size, no slice allocs in algebra methods, package `Intersection` starts from smallest set, `Clear` docs.

### Phase C

- [implemented] Write Phase C API tests (`RetainAll`, `Difference`, `IsSubset` / `IsSuperset` / `IsDisjoint`, `ForEach`, `All`) — see new tests at end of [tests/sets_test.go](../../tests/sets_test.go). Existing `TestSetRetainsAll` keeps covering the deprecated `RetainsAll` name.
- [implemented] User reviews Phase C tests.
- [implemented] Implement Phase C until tests pass (`RetainAll` + deprecated `RetainsAll`, `Difference`, relations, `ForEach`, `All`).
- [implemented] Rename `GetAll` → `AsSlice` (breaking); write self-contained [docs/Sets-v2.0.md](../../docs/Sets-v2.0.md); retitle this plan to v2.0.

## Review findings (detail)

### Panic and danger

- **Nil map on zero-value `Set` (high)** — decided: pointer receivers + lazy init.
- **Negative capacity (medium)** — decided: clamp to 0.
- **Concurrent use (high, runtime fatal)** — clarify comments; no false “thread safe” claim.
- **`Equals` nil vs empty** — decided: treat as equal.

### Memory / CPU notes (Phase B)

- `map[T]struct{}`; pre-size `NewSet`; no `reflect.DeepEqual`; avoid slice allocs in set algebra; smarter `Intersection`.

### API ideas (Phase C)

- `RetainAll` + deprecated `RetainsAll`; `Difference`; `IsSubset` / `IsSuperset` / `IsDisjoint`; `ForEach` + `All() iter.Seq[T]`; `AsSlice` (was `GetAll`).

## How we will test

- Follow existing BDD style in [tests/sets_test.go](../../tests/sets_test.go): GIVEN / WHEN / THEN comment segments; short comment on each test about what it covers.
- Phase A:
  - Zero-value `var s Set[T]`; `Add` must not panic; element must still be present on a later `Contains` / `Size`.
  - `NewSetWithCapacity(-1)` must not panic and behave like capacity 0.
  - `Equals`: `Set{}` vs `NewSet()` (and cleared sets) must be equal when both empty.
- Phase B: existing algebra tests still pass (Option A — no alloc asserts). Package `Intersection` covered by `TestSetsIntersection`.
- Phase C: `TestRetainAll`, `TestSetsDifference`, `TestIsSubset`, `TestIsSuperset`, `TestIsDisjoint`, `TestForEach`, `TestAllIterSeq` (deprecated `RetainsAll` still covered by existing `TestSetRetainsAll`).
- Always keep full existing suite green after each phase implement step.

## Next action

- Phases A, B, and C are **done**. Feature doc: [docs/Sets-v2.0.md](../../docs/Sets-v2.0.md). CHANGELOG 2.0.0 already lists the Sets API additions and the `GetAll` → `AsSlice` break.
