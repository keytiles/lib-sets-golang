# Review / enhancement plan: Sets v1.3

## Header

- Created / last modified: 2026-07-18
- Drafted with AI agent assistance
- Plan file: `review-enhancement-Sets-v1.3-plan.md` (evolves Sets beyond documented v1.2)
- Compatibility: **non-breaking** enhancement of Sets functionality (feature doc 1.2 → 1.3)

## Documentation references

- Feature / module doc this plan builds on: [docs/Sets-v1.2.md](../docs/Sets-v1.2.md)
- Implementation under review:
  - [pkg/kt_sets/set.go](../pkg/kt_sets/set.go)
  - [pkg/kt_sets/sets_functions.go](../pkg/kt_sets/sets_functions.go)
  - [pkg/kt_sets/common.go](../pkg/kt_sets/common.go)
- Tests live in: [tests/sets_test.go](../tests/sets_test.go) (BDD-style GIVEN / WHEN / THEN per coding rules)

## Why are we doing this?

- Review the current Sets implementation (as documented in Sets-v1.2) for dangerous behavior, especially anything that can panic.
- Improve memory use and CPU efficiency in a second phase.
- Optionally expand the public API in a third phase — without breaking existing callers.
- Deliver changes with **TDD**: failing/characterizing tests first → user reviews tests → only then implement.

## Decisions we made

- **Compatibility:** No breaking changes to Sets functionality for existing callers. Prefer additive APIs, deprecated aliases, and behavior fixes that make previously panicking or surprising cases safer/more consistent.
- **Delivery order:** Phase **A** (safety) → Phase **B** (CPU/alloc, no new API) → Phase **C** (API extras). Each phase: tests first, user review, then implementation.
- **Equals:** Zero-value `Set{}` and `NewSet()` empty set **must compare equal** (nil map treated like empty map for equality).
- **Negative capacity:** Keep it simple — **clamp to 0** (no panic, no error return). Apply anywhere we `make` with a caller-supplied capacity (`NewSetWithCapacity`; `Clone` if a negative capacity could reach `make`).
- **Rename `RetainsAll`:** Keep `RetainsAll` as a **deprecated** wrapper; add preferred name `RetainAll` that does the real work. (Phase C, with the API work.)
- **Nil-map / zero-value writes:** **Option 2** — mutating methods use **pointer receivers** (`*Set[T]`) and **lazy-init** `_map` on first write (`if s._map == nil { s._map = make(...) }`). Zero-value `var s Set[T]; s.Add(x)` must work and persist. Value receivers alone cannot do this correctly (assigning a new map only updates the copied receiver). Addressable values keep working via Go’s auto-addressing (`set.Add` on a variable).
- **TDD process (all phases):**
  1. For each agreed problem, add test case(s) first (GIVEN / WHEN / THEN, short comments).
  2. User reviews the tests.
  3. Only after approval: implement until tests pass; then update docs (`Sets-v1.3.md` when behavior stabilizes).
- **`map[T]bool` → `map[T]struct{}`:** Internal-only; treated as non-breaking (Phase B).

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
- Remove `GetAll()` allocations from `Union` / `Intersect` / `Subtract` / `RetainsAll` (iterate maps directly).
- Smarter package `Intersection` (e.g. prefer smaller set).
- Document receiver / `Clear` behavior consistently with pointer mutators.

### Phase C — API / clarity

- Add `RetainAll`; keep `RetainsAll` as deprecated alias.
- Non-mutating package `Difference`.
- `IsSubset` / `IsDisjoint` (and `IsSuperset` if we want symmetry).
- `ForEach` and/or `iter.Seq` to avoid `GetAll` for callers.

## Implementation steps

TDD gate applies before every “implement” step: **tests → user review → implement**.

### Phase A

- [implemented] Write Phase A tests (zero-value Add persists; negative capacity clamp; Equals nil≈empty) — see `TestZeroValueSetAddPersists`, `TestNewSetWithCapacityNegativeClampsToZero`, and Scenario 4 in `TestSetEquals` in [tests/sets_test.go](../tests/sets_test.go).
- [implemented] User reviews Phase A tests.
- [implemented] Implement Phase A until tests pass (pointer mutators + lazy init, capacity clamp, Equals nil≈empty, Union/Intersection comment fix; `main.go` clone usage updated for addressability).
- [planned] Note any doc deltas for later `Sets-v1.3.md` (pointer receivers, zero-value safety, Equals, capacity clamp).

### Phase B

- [planned] Write Phase B tests / benchmarks as agreed (behavior regressions + alloc-sensitive paths where useful).
- [planned] User reviews Phase B tests.
- [planned] Implement Phase B until tests pass.

### Phase C

- [planned] Write Phase C API tests (`RetainAll` / deprecated `RetainsAll`, `Difference`, subset/disjoint, iteration).
- [planned] User reviews Phase C tests.
- [planned] Implement Phase C until tests pass.
- [planned] Write self-contained [docs/Sets-v1.3.md](../docs/Sets-v1.3.md) (changelog vs 1.2, inherit content, AI header).

## Review findings (detail)

### Panic and danger

- **Nil map on zero-value `Set` (high)** — decided: pointer receivers + lazy init.
- **Negative capacity (medium)** — decided: clamp to 0.
- **Concurrent use (high, runtime fatal)** — clarify comments; no false “thread safe” claim.
- **`Equals` nil vs empty** — decided: treat as equal.

### Memory / CPU notes (Phase B)

- `map[T]struct{}`; pre-size `NewSet`; no `reflect.DeepEqual`; avoid `GetAll` in set algebra; smarter `Intersection`.

### API ideas (Phase C)

- `RetainAll` + deprecated `RetainsAll`; `Difference`; subset/disjoint; `ForEach` / `iter.Seq`.

## How we will test

- Follow existing BDD style in [tests/sets_test.go](../tests/sets_test.go): GIVEN / WHEN / THEN comment segments; short comment on each test about what it covers.
- Phase A:
  - Zero-value `var s Set[T]`; `Add` must not panic; element must still be present on a later `Contains` / `Size`.
  - `NewSetWithCapacity(-1)` must not panic and behave like capacity 0.
  - `Equals`: `Set{}` vs `NewSet()` (and cleared sets) must be equal when both empty.
- Phase B: existing algebra tests still pass; add cases/benchmarks if we assert fewer allocations.
- Phase C: new API behavior + deprecated alias still works.
- Always keep full existing suite green after each phase implement step.

## Next action

- Phase A is **done** (tests green). Next: Phase B when ready — tests first (TDD gate), then user review, then implement.
