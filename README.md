# lib-sets-golang

Slim Go `Set` / `ConcurrentSet` for comparable element types — zero third-party dependencies, compile-time type safety.

Package: [`pkg/kt_sets`](pkg/kt_sets) (`kt_sets.Set[T comparable]`, `kt_sets.ConcurrentSet[T comparable]`, shared `kt_sets.ISet[T comparable]`).

Full API notes: [docs/Sets-v2.0.md](docs/Sets-v2.0.md) · package helpers: [docs/SetsFunctions-v2.0.md](docs/SetsFunctions-v2.0.md)

# How to use

It's a taste only — check the package for the full surface.

> **IMPORTANT!** `kt_sets.Set` is **not** thread-safe (intentionally). Use `kt_sets.ConcurrentSet` when sharing a set across goroutines.

Runnable walkthrough (same ideas as below):

```bash
go run ./examples/basic
```

```go
import (
	"fmt"

	"github.com/keytiles/lib-sets-golang/v2/pkg/kt_sets"
)

// ---- Creating Sets

myStringSet := kt_sets.NewSet[string]()
myIntSet := kt_sets.NewSetWithCapacity[int](100, 1, 2, 3)

// ---- Add / remove

wasAdded := myStringSet.Add("a string")                      // true
wasAdded = myStringSet.Add("a string")                       // false — already present
howManyWasAdded := myStringSet.AddAll("one", "two", "three") // 3
howManyWasAdded = myStringSet.AddAll("one", "two", "four")   // 1
wasRemoved := myStringSet.Remove("a string")                 // true
howManyWasRemoved := myStringSet.RemoveAll("one", "three")   // 2

// ---- Inspect

elements := myStringSet.AsSlice() // e.g. ["two", "four"] — order not guaranteed
fmt.Printf("%v\n", myStringSet.String())
_ = myStringSet.Size()
_ = myStringSet.IsEmpty()

// ---- Containment

_ = myStringSet.Contains("two")
_ = myStringSet.ContainsAll("one", "two")
_ = myStringSet.ContainsAny("one", "two")

// ---- In-place algebra (mutates the receiver)

other := kt_sets.NewSet[string]("apple", "orange")
myStringSet.Union(other)
myStringSet.Subtract(other)

// Mutating a clone (Clone returns ISet)
cloned := myStringSet.Clone()
cloned.Intersect(other)

// ---- Relations

_ = myStringSet.IsSubset(kt_sets.NewSet("two", "extra"))
_ = myStringSet.IsDisjoint(kt_sets.NewSet("zzz"))

// ---- Non-mutating helpers (ISet in; Union → *Set, ConcurrentUnion → *ConcurrentSet)

unionSet := kt_sets.Union(myStringSet, other, kt_sets.NewSet[string]("strawberry"))
diffSet := kt_sets.Difference(unionSet, myStringSet)

// ---- Iterate without allocating a slice

myStringSet.ForEach(func(s string) bool {
	fmt.Println("ForEach:", s)
	return true // false stops early
})
for s := range myStringSet.All() {
	fmt.Println("range All:", s)
}

// ---- ConcurrentSet (safe to share across goroutines)

shared := kt_sets.NewConcurrentSet[string]("a", "b")
shared.Add("c")
plain := shared.ToSet()                 // independent *Set snapshot
again := plain.ToConcurrentSet()        // reverse bridge
_ = kt_sets.ConcurrentUnion(myStringSet, shared)
```

# Other libraries

There is a more robust Set implementation [go-set](https://github.com/hashicorp/go-set) from Hashicorp but that seemed to be a bit overkill for our use cases. But also worth checking - maybe a better fit for your stuff?
