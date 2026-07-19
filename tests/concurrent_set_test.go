package kt_sets

import (
	"sync"
	"testing"

	"github.com/keytiles/lib-sets-golang/v2/pkg/kt_sets"
	"github.com/stretchr/testify/require"
)

// Sporadic ConcurrentSet API / facade smoke (not full set-algebra parity — that lives on Set)
func TestAPISmoke(t *testing.T) {

	/* Scenario 1
	   constructors, Add / AddAll, Contains, Size, IsEmpty
	*/

	// ---- GIVEN
	set := kt_sets.NewConcurrentSet[string]()

	// ---- WHEN-THEN cases
	require.True(t, set.IsEmpty())
	require.True(t, set.Add("a"))
	require.False(t, set.Add("a"))
	require.True(t, set.Contains("a"))
	require.Equal(t, 1, set.Size())
	require.Equal(t, 2, set.AddAll("b", "a", "c"))
	require.Equal(t, 3, set.Size())
	require.False(t, set.IsEmpty())

	/* Scenario 2
	   NewConcurrentSetWithCapacity, AsSlice membership, Clear
	*/

	// ---- GIVEN
	set = kt_sets.NewConcurrentSetWithCapacity[string](10, "a", "b", "c")

	// ---- WHEN
	fromSlice := kt_sets.NewSet(set.AsSlice()...)
	// ---- THEN
	require.True(t, fromSlice.Equals(kt_sets.NewSet("a", "b", "c")))

	// ---- WHEN
	set.Clear()
	// ---- THEN
	require.True(t, set.IsEmpty())
	require.Empty(t, set.AsSlice())

	/* Scenario 3
	   Clone independence + Equals
	*/

	// ---- GIVEN
	set = kt_sets.NewConcurrentSet("a", "b", "c")

	// ---- WHEN
	cloned := set.Clone()
	// ---- THEN
	require.True(t, set.Equals(cloned))

	// ---- WHEN
	cloned.Remove("b")
	// ---- THEN
	require.False(t, set.Equals(cloned))
	require.True(t, set.Contains("b"))
	require.False(t, cloned.Contains("b"))

	/* Scenario 4
	   light Union then Subtract membership
	*/

	// ---- GIVEN
	set = kt_sets.NewConcurrentSet("a", "b")
	other := kt_sets.NewConcurrentSet("b", "c")

	// ---- WHEN
	set.Union(other)
	// ---- THEN
	require.Equal(t, 3, set.Size())
	require.True(t, set.Contains("c"))
	require.Equal(t, 2, other.Size())

	// ---- WHEN
	set.Subtract(other)
	// ---- THEN
	require.True(t, set.Contains("a"))
	require.False(t, set.Contains("b"))
	require.Equal(t, 1, set.Size())

}

// ToSet returns an independent snapshot; Set.ToConcurrentSet is the reverse bridge
func TestToSetSnapshot(t *testing.T) {

	// ---- GIVEN
	set := kt_sets.NewConcurrentSet("a", "b")

	// ---- WHEN
	plain := set.ToSet()
	// ---- THEN
	require.True(t, plain.Equals(kt_sets.NewSet("a", "b")))

	// ---- WHEN
	set.Add("c")
	set.Remove("a")
	// ---- THEN
	// snapshot must not reflect later ConcurrentSet mutations
	require.True(t, plain.Equals(kt_sets.NewSet("a", "b")))
	require.True(t, set.Contains("c"))
	require.False(t, set.Contains("a"))

	/* Scenario — reverse bridge: Set.ToConcurrentSet is independent
	 */

	// ---- GIVEN
	plain = kt_sets.NewSet("x", "y")

	// ---- WHEN
	concurrent := plain.ToConcurrentSet()
	plain.Add("z")
	// ---- THEN
	require.True(t, concurrent.Contains("x"))
	require.True(t, concurrent.Contains("y"))
	require.False(t, concurrent.Contains("z"))
	require.Equal(t, 2, concurrent.Size())

}

// ForEach must not hold the lock across the callback (re-entrant Contains/Add must not deadlock)
func TestForEachNoDeadlockOnReentrantContains(t *testing.T) {

	// ---- GIVEN
	set := kt_sets.NewConcurrentSet("a", "b", "c")

	// ---- WHEN / THEN
	// if ForEach held the write/read lock across fn, Contains/Add would deadlock
	set.ForEach(func(element string) bool {
		require.True(t, set.Contains(element))
		_ = set.Add("from-callback")
		return true
	})
	require.True(t, set.Contains("from-callback"))

}

// All yields the same membership as AsSlice
func TestAllMatchesAsSliceMembership(t *testing.T) {

	// ---- GIVEN
	set := kt_sets.NewConcurrentSet("a", "b", "c")

	// ---- WHEN
	fromAll := kt_sets.NewSet[string]()
	for element := range set.All() {
		fromAll.Add(element)
	}
	fromSlice := kt_sets.NewSet(set.AsSlice()...)
	// ---- THEN
	require.True(t, fromAll.Equals(fromSlice))
	require.True(t, fromAll.Equals(kt_sets.NewSet("a", "b", "c")))

}

// Parallel Add of distinct keys; membership complete after WaitGroup (safe under -race)
func TestParallelAddAndContains(t *testing.T) {

	// ---- GIVEN
	const n = 50
	set := kt_sets.NewConcurrentSetWithCapacity[int](n)
	var wg sync.WaitGroup
	wg.Add(n)

	// ---- WHEN
	for i := 0; i < n; i++ {
		i := i
		go func() {
			defer wg.Done()
			set.Add(i)
		}()
	}
	wg.Wait()

	// ---- THEN
	require.Equal(t, n, set.Size())
	for i := 0; i < n; i++ {
		require.True(t, set.Contains(i))
	}

}

// Verifies ConcurrentSet.Equals against a *Set other and against a nil ISet
func TestConcurrentSetEqualsCrossTypeAndNil(t *testing.T) {

	/* Scenario 1
	   same vs different membership when other is plain *Set
	*/

	// ---- GIVEN
	concurrent := kt_sets.NewConcurrentSet("a", "b", "c")
	plain := kt_sets.NewSet("a", "b", "c")
	different := kt_sets.NewSet("a", "b")

	// ---- WHEN-THEN
	// membership compared via ISet — concrete type of other must not matter
	require.True(t, concurrent.Equals(plain))
	require.False(t, concurrent.Equals(different))

	/* Scenario 2
	   nil other is treated like an empty set
	*/

	// ---- GIVEN
	empty := kt_sets.NewConcurrentSet[string]()
	nonEmpty := kt_sets.NewConcurrentSet("x")

	// ---- WHEN-THEN
	require.True(t, empty.Equals(nil))
	require.False(t, nonEmpty.Equals(nil))
}

// Verifies ConcurrentSet IsSubset / IsSuperset / IsDisjoint with *Set and nil others
func TestConcurrentSetRelationsCrossTypeAndNil(t *testing.T) {

	/* Scenario 1
	   IsSubset — cross-type membership and nil other
	*/

	// ---- GIVEN
	csSmall := kt_sets.NewConcurrentSet("a", "b")
	csLarge := kt_sets.NewConcurrentSet("a", "b", "c")
	plainLarge := kt_sets.NewSet("a", "b", "c")
	plainOther := kt_sets.NewSet("x", "y")
	empty := kt_sets.NewConcurrentSet[string]()

	// ---- WHEN-THEN
	require.True(t, csSmall.IsSubset(plainLarge))
	require.False(t, csLarge.IsSubset(plainOther))
	// empty ⊆ nil; non-empty is not a subset of nil
	require.True(t, empty.IsSubset(nil))
	require.False(t, csSmall.IsSubset(nil))

	/* Scenario 2
	   IsSuperset — cross-type membership and nil other
	*/

	// ---- WHEN-THEN
	require.True(t, csLarge.IsSuperset(kt_sets.NewSet("a", "b")))
	require.False(t, csSmall.IsSuperset(plainLarge))
	// every set is a superset of nil/empty
	require.True(t, csLarge.IsSuperset(nil))
	require.True(t, empty.IsSuperset(nil))

	/* Scenario 3
	   IsDisjoint — cross-type membership and nil other
	*/

	// ---- WHEN-THEN
	require.True(t, csSmall.IsDisjoint(plainOther))
	require.False(t, csSmall.IsDisjoint(plainLarge))
	// disjoint from nil (no shared elements)
	require.True(t, csSmall.IsDisjoint(nil))
	require.True(t, empty.IsDisjoint(nil))
}

// Verifies ConcurrentSet in-place Union / Intersect / Subtract with *Set and nil others
func TestConcurrentSetAlgebraCrossTypeAndNil(t *testing.T) {

	/* Scenario 1
	   Union with *Set other — receiver changes; other left unchanged
	*/

	// ---- GIVEN
	set := kt_sets.NewConcurrentSet("a", "b")
	other := kt_sets.NewSet("b", "c")

	// ---- WHEN
	set.Union(other)
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewConcurrentSet("a", "b", "c")))
	require.True(t, other.Equals(kt_sets.NewSet("b", "c")))

	/* Scenario 2
	   Intersect with *Set other — receiver changes; other left unchanged
	*/

	// ---- GIVEN
	set = kt_sets.NewConcurrentSet("a", "b", "c")
	other = kt_sets.NewSet("b", "c", "d")
	// ---- WHEN
	set.Intersect(other)
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewConcurrentSet("b", "c")))
	require.True(t, other.Equals(kt_sets.NewSet("b", "c", "d")))

	/* Scenario 3
	   Subtract with *Set other — receiver changes; other left unchanged
	*/

	// ---- GIVEN
	set = kt_sets.NewConcurrentSet("a", "b", "c")
	other = kt_sets.NewSet("b", "x")
	// ---- WHEN
	set.Subtract(other)
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewConcurrentSet("a", "c")))
	require.True(t, other.Equals(kt_sets.NewSet("b", "x")))

	/* Scenario 4
	   nil other — Union and Subtract are no-ops; Intersect clears the receiver
	*/

	// ---- GIVEN
	set = kt_sets.NewConcurrentSet("a", "b")
	// ---- WHEN
	set.Union(nil)
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewConcurrentSet("a", "b")))

	// ---- WHEN
	set.Subtract(nil)
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewConcurrentSet("a", "b")))

	// ---- WHEN
	set.Intersect(nil)
	// ---- THEN
	require.True(t, set.IsEmpty())
}
