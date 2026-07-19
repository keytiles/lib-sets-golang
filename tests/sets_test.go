package kt_sets

import (
	"testing"

	"github.com/keytiles/lib-sets-golang/v2/pkg/kt_sets"
	"github.com/stretchr/testify/require"
)

// We will use .Equals method a lot in other tests so better to well test it
func TestSetEquals(t *testing.T) {

	/* Scenario 1
	   empty sets
	*/

	// ---- GIVEN
	emptySet1 := kt_sets.NewSet[string]()
	emptySet2 := kt_sets.NewSetWithCapacity[string](100)

	// ---- WHEN-THEN cases
	// reflexivity
	require.True(t, emptySet1.Equals(emptySet1))
	// symmetric
	require.True(t, emptySet1.Equals(emptySet2))
	require.True(t, emptySet2.Equals(emptySet1))

	/* Scenario 2
	   non empty but equals sets
	   with mixed order
	*/

	// ---- GIVEN
	set1 := kt_sets.NewSet("a", "b", "c")
	set2 := kt_sets.NewSetWithCapacity[string](100, "c", "a", "b")

	// ---- WHEN-THEN cases
	// reflexivity
	require.True(t, set1.Equals(set2))
	// symmetric
	require.True(t, set1.Equals(set2))
	require.True(t, set2.Equals(set1))

	/* Scenario 3
	   non empty, same sized but not equals sets
	*/

	// ---- GIVEN
	set1 = kt_sets.NewSet("a", "b", "c")
	set2 = kt_sets.NewSetWithCapacity[string](100, "c", "a", "d")

	// ---- WHEN-THEN cases
	// reflexivity
	require.False(t, set1.Equals(set2))
	// symmetric
	require.False(t, set1.Equals(set2))
	require.False(t, set2.Equals(set1))

	/* Scenario 4
	   zero-value Set (nil map) must equal NewSet() empty set
	*/

	// ---- GIVEN
	var zeroSet kt_sets.Set[string]
	emptySet := kt_sets.NewSet[string]()

	// ---- WHEN-THEN cases
	require.True(t, zeroSet.Equals(&zeroSet))
	require.True(t, zeroSet.Equals(emptySet))
	require.True(t, emptySet.Equals(&zeroSet))

	// cleared non-empty set should also equal zero / empty
	// ---- GIVEN
	cleared := kt_sets.NewSet("a", "b")
	// ---- WHEN
	cleared.Clear()
	// ---- THEN
	require.True(t, cleared.Equals(emptySet))
	require.True(t, cleared.Equals(&zeroSet))

}

// Zero-value Set must accept Add without panic and keep elements across calls (lazy map init via pointer receivers)
func TestZeroValueSetAddPersists(t *testing.T) {

	// ---- GIVEN
	var set kt_sets.Set[string]

	// ---- WHEN
	wasAdded := set.Add("a")
	// ---- THEN
	require.True(t, wasAdded)
	require.True(t, set.Contains("a"))
	require.Equal(t, 1, set.Size())

	// ---- WHEN
	// second write must still see the map created by the first Add (not a discarded receiver copy)
	wasAdded = set.Add("b")
	// ---- THEN
	require.True(t, wasAdded)
	require.True(t, set.Contains("a"))
	require.True(t, set.Contains("b"))
	require.Equal(t, 2, set.Size())
	require.True(t, set.Equals(kt_sets.NewSet("a", "b")))

}

// Negative capacity must not panic; behaves like capacity 0
func TestNewSetWithCapacityNegativeClampsToZero(t *testing.T) {

	// ---- GIVEN / WHEN
	empty := kt_sets.NewSetWithCapacity[string](-1)
	// ---- THEN
	require.True(t, empty.IsEmpty())
	require.True(t, empty.Equals(kt_sets.NewSet[string]()))

	// ---- GIVEN / WHEN
	seeded := kt_sets.NewSetWithCapacity[string](-1, "x")
	// ---- THEN
	require.True(t, seeded.Contains("x"))
	require.Equal(t, 1, seeded.Size())
	require.True(t, seeded.Equals(kt_sets.NewSet("x")))

}

func TestSetBasicAddAndRemoveAndSize(t *testing.T) {

	// ---- GIVEN
	set := kt_sets.NewSet("a", "b", "c")

	// ---- WHEN
	wasRemoved := set.Remove("b")
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewSet("a", "c")))
	require.True(t, wasRemoved)
	require.Equal(t, 2, set.Size())

	// ---- WHEN
	// removing again - should not matter
	wasRemoved = set.Remove("b")
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewSet("c", "a")))
	require.False(t, wasRemoved)
	require.Equal(t, 2, set.Size())

	// ---- WHEN
	// adding back
	wasAdded := set.Add("b")
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewSet("a", "b", "c")))
	require.True(t, wasAdded)
	require.Equal(t, 3, set.Size())

	// ---- WHEN
	// adding back again - should not matter
	wasAdded = set.Add("b")
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewSet("a", "b", "c")))
	require.False(t, wasAdded)
	require.Equal(t, 3, set.Size())

}

func TestSetMultipleAdd(t *testing.T) {

	// ---- GIVEN
	set := kt_sets.NewSetWithCapacity(100, "a", "b", "c")

	// ---- WHEN
	// adding multiple elements
	howManyWasAdded := set.AddAll("b", "d", "a", "e")
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewSet("a", "b", "c", "d", "e")))
	require.Equal(t, 2, howManyWasAdded)

	// ---- WHEN
	// adding existings
	howManyWasAdded = set.AddAll("a", "b")
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewSet("a", "b", "c", "d", "e")))
	require.Equal(t, 0, howManyWasAdded)

}

func TestSetMultipleRemove(t *testing.T) {

	// ---- GIVEN
	set := kt_sets.NewSet("a", "b", "c")

	// ---- WHEN
	// adding multiple elements
	howManyWasRemoved := set.RemoveAll("b", "d", "a", "e")
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewSet("c")))
	require.Equal(t, 2, howManyWasRemoved)

	// ---- WHEN
	// adding existings
	howManyWasRemoved = set.RemoveAll("a", "b")
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewSet("c")))
	require.Equal(t, 0, howManyWasRemoved)

}

func TestSetClear(t *testing.T) {

	// ---- GIVEN
	set := kt_sets.NewSet("a", "b", "c")

	// ---- WHEN
	// adding multiple elements
	set.Clear()
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewSet[string]()))
	require.Equal(t, 0, set.Size())

}

func TestSetRetainsAll(t *testing.T) {

	// ---- GIVEN
	set := kt_sets.NewSetWithCapacity(100, "a", "b", "c", "d")

	// ---- WHEN
	// retaining multiple elements
	howManyWasRemoved, howManyWasRetained := set.RetainsAll("b", "d", "a", "e")
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewSet("a", "b", "d")))
	require.Equal(t, 3, howManyWasRetained)
	require.Equal(t, 1, howManyWasRemoved)

}

func TestSetCloning(t *testing.T) {

	// ---- GIVEN
	set := kt_sets.NewSet("a", "b", "c")
	// ---- WHEN
	clonedSet := set.Clone()
	// ---- THEN
	require.True(t, set.Equals(clonedSet))

	// ---- WHEN
	// manipulating the clone should not affect the original
	clonedSet.Remove("b")
	// ---- THEN
	require.False(t, set.Equals(clonedSet))
	require.True(t, set.Equals(kt_sets.NewSet("a", "b", "c")))

	// ---- WHEN
	// testing the clone with capacity
	clonedSet = set.Clone(100)
	// ---- THEN
	require.True(t, set.Equals(clonedSet))

}

func TestSetUnion(t *testing.T) {

	// ---- GIVEN
	set1 := kt_sets.NewSet("a", "b", "c")
	set2 := kt_sets.NewSet("c", "d", "e")

	// reflexivity
	// ---- WHEN
	set1.Union(set1)
	// ---- THEN
	// set1 not changed
	require.True(t, set1.Equals(kt_sets.NewSet("a", "b", "c")))

	// ---- WHEN
	set1.Union(set2)
	// ---- THEN
	// set2 not changed
	require.True(t, set2.Equals(kt_sets.NewSet("c", "d", "e")))
	require.True(t, set1.Equals(kt_sets.NewSet("a", "b", "c", "d", "e")))
}

func TestSetIntersection(t *testing.T) {

	// ---- GIVEN
	set1 := kt_sets.NewSet("a", "b", "c")
	set2 := kt_sets.NewSet("c", "d", "e")

	// reflexivity
	// ---- WHEN
	set1.Intersect(set1)
	// ---- THEN
	// set1 not changed
	require.True(t, set1.Equals(kt_sets.NewSet("a", "b", "c")))

	// ---- WHEN
	set1.Intersect(set2)
	// ---- THEN
	// set2 not changed
	require.True(t, set2.Equals(kt_sets.NewSet("c", "d", "e")))
	require.True(t, set1.Equals(kt_sets.NewSet("c")))

}

func TestSetSubtract(t *testing.T) {

	// ---- GIVEN
	set1 := kt_sets.NewSet("a", "b", "c")
	set2 := kt_sets.NewSet("c", "d", "e")

	// ---- WHEN
	set1.Subtract(set1)
	// ---- THEN
	// set1 should become empty
	require.Equal(t, 0, set1.Size())

	// ---- GIVEN
	// set1 restored
	set1 = kt_sets.NewSet("a", "b", "c")

	// ---- WHEN
	set1.Subtract(set2)
	// ---- THEN
	// set2 not changed
	require.True(t, set2.Equals(kt_sets.NewSet("c", "d", "e")))
	require.True(t, set1.Equals(kt_sets.NewSet("a", "b")))
}

// RetainAll keeps only listed elements (preferred name for RetainsAll)
func TestRetainAll(t *testing.T) {

	// ---- GIVEN
	set := kt_sets.NewSetWithCapacity(100, "a", "b", "c", "d")

	// ---- WHEN
	howManyWasRemoved, howManyWasRetained := set.RetainAll("b", "d", "a", "e")
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewSet("a", "b", "d")))
	require.Equal(t, 3, howManyWasRetained)
	require.Equal(t, 1, howManyWasRemoved)

}

// IsSubset reports whether every element of the receiver is in the other set
func TestIsSubset(t *testing.T) {

	// ---- GIVEN
	small := kt_sets.NewSet("a", "b")
	large := kt_sets.NewSet("a", "b", "c")
	other := kt_sets.NewSet("x", "y")
	empty := kt_sets.NewSet[string]()

	// ---- WHEN-THEN
	require.True(t, small.IsSubset(large))
	require.False(t, large.IsSubset(small))
	require.False(t, small.IsSubset(other))
	require.True(t, empty.IsSubset(large))
	require.True(t, empty.IsSubset(empty))
	require.True(t, small.IsSubset(small))

}

// IsSuperset reports whether the receiver contains every element of the other set
func TestIsSuperset(t *testing.T) {

	// ---- GIVEN
	small := kt_sets.NewSet("a", "b")
	large := kt_sets.NewSet("a", "b", "c")
	other := kt_sets.NewSet("x", "y")
	empty := kt_sets.NewSet[string]()

	// ---- WHEN-THEN
	require.True(t, large.IsSuperset(small))
	require.False(t, small.IsSuperset(large))
	require.False(t, small.IsSuperset(other))
	require.True(t, large.IsSuperset(empty))
	require.True(t, empty.IsSuperset(empty))
	require.True(t, small.IsSuperset(small))
	// mirrors subset from the other side
	require.Equal(t, large.IsSuperset(small), small.IsSubset(large))

}

// IsDisjoint reports whether the two sets share no elements
func TestIsDisjoint(t *testing.T) {

	// ---- GIVEN
	set1 := kt_sets.NewSet("a", "b")
	set2 := kt_sets.NewSet("c", "d")
	set3 := kt_sets.NewSet("b", "c")
	empty := kt_sets.NewSet[string]()

	// ---- WHEN-THEN
	require.True(t, set1.IsDisjoint(set2))
	require.True(t, set2.IsDisjoint(set1))
	require.False(t, set1.IsDisjoint(set3))
	require.True(t, set1.IsDisjoint(empty))
	require.True(t, empty.IsDisjoint(empty))

}

// ForEach visits each element; returning false from the callback stops early
func TestForEach(t *testing.T) {

	// ---- GIVEN
	set := kt_sets.NewSet("a", "b", "c")

	// ---- WHEN
	seen := kt_sets.NewSet[string]()
	set.ForEach(func(element string) bool {
		seen.Add(element)
		return true
	})
	// ---- THEN
	require.True(t, seen.Equals(set))

	// ---- WHEN
	// early stop after first visit
	visitCount := 0
	set.ForEach(func(element string) bool {
		visitCount++
		return false
	})
	// ---- THEN
	require.Equal(t, 1, visitCount)

}

// All returns an iter.Seq that yields the same membership as AsSlice (order not guaranteed)
func TestAllIterSeq(t *testing.T) {

	// ---- GIVEN
	set := kt_sets.NewSet("a", "b", "c")

	// ---- WHEN
	collected := kt_sets.NewSet[string]()
	for element := range set.All() {
		collected.Add(element)
	}
	// ---- THEN
	require.True(t, collected.Equals(set))
	require.Equal(t, set.Size(), collected.Size())

}

// Verifies *Set.Equals against a *ConcurrentSet other and against a nil ISet
func TestSetEqualsCrossTypeAndNil(t *testing.T) {

	/* Scenario 1
	   same vs different membership when other is ConcurrentSet
	*/

	// ---- GIVEN
	plain := kt_sets.NewSet("a", "b", "c")
	concurrent := kt_sets.NewConcurrentSet("a", "b", "c")
	different := kt_sets.NewConcurrentSet("a", "b")

	// ---- WHEN-THEN
	// membership compared via ISet — concrete type of other must not matter
	require.True(t, plain.Equals(concurrent))
	require.False(t, plain.Equals(different))

	/* Scenario 2
	   nil other is treated like an empty set
	*/

	// ---- GIVEN
	empty := kt_sets.NewSet[string]()
	nonEmpty := kt_sets.NewSet("x")

	// ---- WHEN-THEN
	require.True(t, empty.Equals(nil))
	require.False(t, nonEmpty.Equals(nil))
}

// Verifies *Set IsSubset / IsSuperset / IsDisjoint with ConcurrentSet and nil others
func TestSetRelationsCrossTypeAndNil(t *testing.T) {

	/* Scenario 1
	   IsSubset — cross-type membership and nil other
	*/

	// ---- GIVEN
	plainSmall := kt_sets.NewSet("a", "b")
	plainLarge := kt_sets.NewSet("a", "b", "c")
	csLarge := kt_sets.NewConcurrentSet("a", "b", "c")
	csOther := kt_sets.NewConcurrentSet("x", "y")
	empty := kt_sets.NewSet[string]()

	// ---- WHEN-THEN
	require.True(t, plainSmall.IsSubset(csLarge))
	require.False(t, plainLarge.IsSubset(csOther))
	// empty ⊆ nil; non-empty is not a subset of nil
	require.True(t, empty.IsSubset(nil))
	require.False(t, plainSmall.IsSubset(nil))

	/* Scenario 2
	   IsSuperset — cross-type membership and nil other
	*/

	// ---- WHEN-THEN
	require.True(t, plainLarge.IsSuperset(kt_sets.NewConcurrentSet("a", "b")))
	require.False(t, plainSmall.IsSuperset(csLarge))
	// every set is a superset of nil/empty
	require.True(t, plainLarge.IsSuperset(nil))
	require.True(t, empty.IsSuperset(nil))

	/* Scenario 3
	   IsDisjoint — cross-type membership and nil other
	*/

	// ---- WHEN-THEN
	require.True(t, plainSmall.IsDisjoint(csOther))
	require.False(t, plainSmall.IsDisjoint(csLarge))
	// disjoint from nil (no shared elements)
	require.True(t, plainSmall.IsDisjoint(nil))
	require.True(t, empty.IsDisjoint(nil))
}

// Verifies *Set in-place Union / Intersect / Subtract with ConcurrentSet and nil others
func TestSetAlgebraCrossTypeAndNil(t *testing.T) {

	/* Scenario 1
	   Union with ConcurrentSet other — receiver changes; other left unchanged
	*/

	// ---- GIVEN
	set := kt_sets.NewSet("a", "b")
	other := kt_sets.NewConcurrentSet("b", "c")

	// ---- WHEN
	set.Union(other)
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewSet("a", "b", "c")))
	require.True(t, other.Equals(kt_sets.NewConcurrentSet("b", "c")))

	/* Scenario 2
	   Intersect with ConcurrentSet other — receiver changes; other left unchanged
	*/

	// ---- GIVEN
	set = kt_sets.NewSet("a", "b", "c")
	other = kt_sets.NewConcurrentSet("b", "c", "d")
	// ---- WHEN
	set.Intersect(other)
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewSet("b", "c")))
	require.True(t, other.Equals(kt_sets.NewConcurrentSet("b", "c", "d")))

	/* Scenario 3
	   Subtract with ConcurrentSet other — receiver changes; other left unchanged
	*/

	// ---- GIVEN
	set = kt_sets.NewSet("a", "b", "c")
	other = kt_sets.NewConcurrentSet("b", "x")
	// ---- WHEN
	set.Subtract(other)
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewSet("a", "c")))
	require.True(t, other.Equals(kt_sets.NewConcurrentSet("b", "x")))

	/* Scenario 4
	   nil other — Union and Subtract are no-ops; Intersect clears the receiver
	*/

	// ---- GIVEN
	set = kt_sets.NewSet("a", "b")
	// ---- WHEN
	set.Union(nil)
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewSet("a", "b")))

	// ---- WHEN
	set.Subtract(nil)
	// ---- THEN
	require.True(t, set.Equals(kt_sets.NewSet("a", "b")))

	// ---- WHEN
	set.Intersect(nil)
	// ---- THEN
	require.True(t, set.IsEmpty())
}
