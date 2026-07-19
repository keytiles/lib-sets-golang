# Versioning policy

We are following [Semantic versioning](https://semver.org/) in this library

We will mark these with Git Tags

# Changes in releases

## release 2.0.1

**Preferred 2.0 line.** Prefer this over `v2.0.0`.

Breaking:
- Standardizing internal folder structure into `pkg` folder - like in every other libs.
- Renaming / moving folder "ktsets" to standard `pkg/kt_sets` - following pattern of other libs.
- Separating tests from the code into new folder `tests`. (You can read arguments in [coding-rules-and-best-practices.md](agents/coding-rules-and-best-practices.md))
- Renamed `Set.GetAll()` → `Set.AsSlice()` (clearer vs new `All()` iterator; no deprecated alias)
- `NewSet` / `NewSetWithCapacity` return `*Set[T]` (not value `Set[T]`)
- `Clone` returns `ISet[T]`; multi-set methods (`Equals`, `Union`, …) take `ISet[T]`
- Package `Union` / `Intersection` / `Difference` take `...ISet[T]` / `ISet[T]` and return `*Set[T]`
- `ConcurrentSet.ToSet()` returns `*Set[T]`

New features:
- Applying new Keytiles lib standards
  - Introducing constant `LIB_NAME`
  - Based on the above introducing constants `PACKAGE_NAME` in all packages - used as a prefix for kt_errors.Fault sources and Logging
- Improvements to "no panic raised ever" direction - added new test cases to explicitly verify scenarios.
- New methods and possibilities added to Sets and utility helpers:
  - `RetainAll` (preferred; `RetainsAll` kept as deprecated alias)
  - `IsSubset`, `IsSuperset`, `IsDisjoint`
  - `ForEach`, `All()` (`iter.Seq` — iterate without `AsSlice` allocation)
  - Package `Difference` (non-mutating a − b)
  - Zero-value `Set` is safe to write to (pointer receivers + lazy map init); `Equals` treats nil/empty map as equal; negative capacity clamped to 0
  - `ConcurrentSet` — thread-safe set (`*ConcurrentSet[T]` wrapping `Set` + `RWMutex`); `ToSet()` / `Set.ToConcurrentSet()` bridges; `ForEach`/`All` unlock before callbacks
- `ISet[T comparable]` — shared interface for `*Set` and `*ConcurrentSet`
- `ConcurrentUnion` / `ConcurrentIntersection` / `ConcurrentDifference` (return `*ConcurrentSet[T]`)
- Package helpers accept mixed `*Set` / `*ConcurrentSet` inputs

Upgrades:
- Golang 1.26.0 is used from now

## release 2.0.0

**DO NOT USE.** Superseded immediately by **2.0.1**.

## release 1.2.0

Fixes:  
 * Set.Clear() method was fixed

New features:  
 * Set can be created with initial capacity to reduce allocations - .NewSetWithCapacity() was added
 * .Clone() method from now on also can take an optional capacity for the new clone

Breaking changes:  
-


## release 1.1.0

Initial usable release
