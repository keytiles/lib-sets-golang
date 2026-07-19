package kt_sets

import (
	"testing"

	"github.com/keytiles/lib-sets-golang/v2/pkg/kt_sets"
	"github.com/stretchr/testify/require"
)

func TestSetsUnion(t *testing.T) {

	/* Scenario 1
	   two overlapping sets — result is union; inputs unchanged
	*/

	// ---- GIVEN
	set1 := kt_sets.NewSet("a", "b", "c")
	set2 := kt_sets.NewSet("c", "d", "e")

	// ---- WHEN
	union := kt_sets.Union(set1, set2)
	// ---- THEN
	require.True(t, set1.Equals(kt_sets.NewSet("a", "b", "c")))
	require.True(t, set2.Equals(kt_sets.NewSet("c", "d", "e")))
	require.True(t, union.Equals(kt_sets.NewSet("a", "b", "c", "d", "e")))

	/* Scenario 2
	   no arguments → empty set
	*/

	// ---- WHEN
	emptyUnion := kt_sets.Union[string]()
	// ---- THEN
	require.True(t, emptyUnion.IsEmpty())

	/* Scenario 3
	   single argument → clone (independent of input)
	*/

	// ---- GIVEN
	only := kt_sets.NewSet("x", "y")
	// ---- WHEN
	cloned := kt_sets.Union(only)
	cloned.Add("z")
	// ---- THEN
	require.True(t, cloned.Equals(kt_sets.NewSet("x", "y", "z")))
	require.True(t, only.Equals(kt_sets.NewSet("x", "y")))

	/* Scenario 4
	   three sets
	*/

	// ---- GIVEN
	a := kt_sets.NewSet("a")
	b := kt_sets.NewSet("b")
	c := kt_sets.NewSet("c")
	// ---- WHEN
	three := kt_sets.Union(a, b, c)
	// ---- THEN
	require.True(t, three.Equals(kt_sets.NewSet("a", "b", "c")))
	require.True(t, a.Equals(kt_sets.NewSet("a")))
	require.True(t, b.Equals(kt_sets.NewSet("b")))
	require.True(t, c.Equals(kt_sets.NewSet("c")))

	/* Scenario 5
	   zero-value Set as input
	*/

	// ---- GIVEN
	var zero kt_sets.Set[string]
	seeded := kt_sets.NewSet("p")
	// ---- WHEN
	fromZero := kt_sets.Union(&zero, seeded)
	// ---- THEN
	require.True(t, fromZero.Equals(kt_sets.NewSet("p")))
	require.True(t, zero.IsEmpty())
}

// Package Intersection returns a new set and must leave inputs unchanged
func TestSetsIntersection(t *testing.T) {

	/* Scenario 1
	   two overlapping sets
	*/

	// ---- GIVEN
	set1 := kt_sets.NewSet("a", "b", "c")
	set2 := kt_sets.NewSet("c", "d", "e")

	// ---- WHEN
	intersection := kt_sets.Intersection(set1, set2)
	// ---- THEN
	require.True(t, set1.Equals(kt_sets.NewSet("a", "b", "c")))
	require.True(t, set2.Equals(kt_sets.NewSet("c", "d", "e")))
	require.True(t, intersection.Equals(kt_sets.NewSet("c")))

	/* Scenario 2
	   no arguments → empty set
	*/

	// ---- WHEN
	emptyInter := kt_sets.Intersection[string]()
	// ---- THEN
	require.True(t, emptyInter.IsEmpty())

	/* Scenario 3
	   single argument → clone (independent of input)
	*/

	// ---- GIVEN
	only := kt_sets.NewSet("m", "n")
	// ---- WHEN
	cloned := kt_sets.Intersection(only)
	cloned.Remove("m")
	// ---- THEN
	require.True(t, cloned.Equals(kt_sets.NewSet("n")))
	require.True(t, only.Equals(kt_sets.NewSet("m", "n")))

	/* Scenario 4
	   three sets with different sizes — starts from smallest; common element only
	*/

	// ---- GIVEN
	large := kt_sets.NewSet("a", "b", "c", "d", "e")
	medium := kt_sets.NewSet("c", "d", "e", "f")
	small := kt_sets.NewSet("d", "x") // smallest; intersection should be {d}
	// ---- WHEN
	inter3 := kt_sets.Intersection(large, medium, small)
	// ---- THEN
	require.True(t, inter3.Equals(kt_sets.NewSet("d")))
	require.True(t, large.Equals(kt_sets.NewSet("a", "b", "c", "d", "e")))
	require.True(t, medium.Equals(kt_sets.NewSet("c", "d", "e", "f")))
	require.True(t, small.Equals(kt_sets.NewSet("d", "x")))

	/* Scenario 5
	   disjoint sets → empty intersection
	*/

	// ---- GIVEN
	left := kt_sets.NewSet("a", "b")
	right := kt_sets.NewSet("c", "d")
	// ---- WHEN
	disjoint := kt_sets.Intersection(left, right)
	// ---- THEN
	require.True(t, disjoint.IsEmpty())
	require.True(t, left.Equals(kt_sets.NewSet("a", "b")))
	require.True(t, right.Equals(kt_sets.NewSet("c", "d")))

	/* Scenario 6
	   result independence — mutating result does not affect inputs
	*/

	// ---- GIVEN
	s1 := kt_sets.NewSet("a", "b")
	s2 := kt_sets.NewSet("b", "c")
	// ---- WHEN
	result := kt_sets.Intersection(s1, s2)
	result.Add("z")
	// ---- THEN
	require.True(t, result.Equals(kt_sets.NewSet("b", "z")))
	require.True(t, s1.Equals(kt_sets.NewSet("a", "b")))
	require.True(t, s2.Equals(kt_sets.NewSet("b", "c")))

	/* Scenario 7
	   zero-value Set as input
	*/

	// ---- GIVEN
	var zero kt_sets.Set[string]
	other := kt_sets.NewSet("q")
	// ---- WHEN
	fromZero := kt_sets.Intersection(&zero, other)
	// ---- THEN
	require.True(t, fromZero.IsEmpty())
}

// Package Difference returns a−b and leaves inputs unchanged
func TestSetsDifference(t *testing.T) {

	/* Scenario 1
	   overlapping sets — a − b
	*/

	// ---- GIVEN
	set1 := kt_sets.NewSet("a", "b", "c")
	set2 := kt_sets.NewSet("c", "d", "e")

	// ---- WHEN
	diff := kt_sets.Difference(set1, set2)
	// ---- THEN
	require.True(t, set1.Equals(kt_sets.NewSet("a", "b", "c")))
	require.True(t, set2.Equals(kt_sets.NewSet("c", "d", "e")))
	require.True(t, diff.Equals(kt_sets.NewSet("a", "b")))

	/* Scenario 2
	   b shares nothing with a → result equals a (clone)
	*/

	// ---- GIVEN
	a := kt_sets.NewSet("a", "b")
	b := kt_sets.NewSet("x", "y")
	// ---- WHEN
	diffNoOverlap := kt_sets.Difference(a, b)
	diffNoOverlap.Add("z")
	// ---- THEN
	require.True(t, diffNoOverlap.Equals(kt_sets.NewSet("a", "b", "z")))
	require.True(t, a.Equals(kt_sets.NewSet("a", "b")))
	require.True(t, b.Equals(kt_sets.NewSet("x", "y")))

	/* Scenario 3
	   empty a → empty result
	*/

	// ---- GIVEN
	emptyA := kt_sets.NewSet[string]()
	nonEmptyB := kt_sets.NewSet("c")
	// ---- WHEN
	diffEmptyA := kt_sets.Difference(emptyA, nonEmptyB)
	// ---- THEN
	require.True(t, diffEmptyA.IsEmpty())
	require.True(t, emptyA.IsEmpty())
	require.True(t, nonEmptyB.Equals(kt_sets.NewSet("c")))

	/* Scenario 4
	   Difference(a, a) → empty
	*/

	// ---- GIVEN
	same := kt_sets.NewSet("a", "b", "c")
	// ---- WHEN
	diffSelf := kt_sets.Difference(same, same)
	// ---- THEN
	require.True(t, diffSelf.IsEmpty())
	require.True(t, same.Equals(kt_sets.NewSet("a", "b", "c")))

	/* Scenario 5
	   zero-value Set as a
	*/

	// ---- GIVEN
	var zero kt_sets.Set[string]
	other := kt_sets.NewSet("r")
	// ---- WHEN
	fromZero := kt_sets.Difference(&zero, other)
	// ---- THEN
	require.True(t, fromZero.IsEmpty())
}

// ConcurrentSet implements ISet — can be passed directly to package helpers (result is still *Set)
func TestSetsFunctionsWithConcurrentSetInputs(t *testing.T) {

	// ---- GIVEN
	cs1 := kt_sets.NewConcurrentSet("x", "y", "z")
	cs2 := kt_sets.NewConcurrentSet("y", "z", "w")

	// ---- WHEN
	union := kt_sets.Union(cs1, cs2)
	inter := kt_sets.Intersection(cs1, cs2)
	diff := kt_sets.Difference(cs1, cs2)

	// ---- THEN
	require.True(t, union.Equals(kt_sets.NewSet("x", "y", "z", "w")))
	require.True(t, inter.Equals(kt_sets.NewSet("y", "z")))
	require.True(t, diff.Equals(kt_sets.NewSet("x")))
	require.True(t, cs1.Equals(kt_sets.NewConcurrentSet("x", "y", "z")))
	require.True(t, cs2.Equals(kt_sets.NewConcurrentSet("y", "z", "w")))
}

// Mixed *Set and *ConcurrentSet inputs; Union/Intersection/Difference still return *Set
func TestSetsFunctionsMixedInputs(t *testing.T) {

	// ---- GIVEN
	plain := kt_sets.NewSet("a", "b", "c")
	concurrent := kt_sets.NewConcurrentSet("c", "d")

	// ---- WHEN
	union := kt_sets.Union(plain, concurrent)
	inter := kt_sets.Intersection(plain, concurrent)
	diff := kt_sets.Difference(plain, concurrent)

	// ---- THEN
	require.True(t, union.Equals(kt_sets.NewSet("a", "b", "c", "d")))
	require.True(t, inter.Equals(kt_sets.NewSet("c")))
	require.True(t, diff.Equals(kt_sets.NewSet("a", "b")))
	require.True(t, plain.Equals(kt_sets.NewSet("a", "b", "c")))
	require.True(t, concurrent.Equals(kt_sets.NewConcurrentSet("c", "d")))
}

func TestConcurrentSetsUnion(t *testing.T) {

	/* Scenario 1
	   two ConcurrentSets → *ConcurrentSet result; inputs unchanged
	*/

	// ---- GIVEN
	cs1 := kt_sets.NewConcurrentSet("a", "b", "c")
	cs2 := kt_sets.NewConcurrentSet("c", "d", "e")

	// ---- WHEN
	union := kt_sets.ConcurrentUnion(cs1, cs2)
	// ---- THEN
	require.True(t, union.Equals(kt_sets.NewConcurrentSet("a", "b", "c", "d", "e")))
	require.True(t, cs1.Equals(kt_sets.NewConcurrentSet("a", "b", "c")))
	require.True(t, cs2.Equals(kt_sets.NewConcurrentSet("c", "d", "e")))

	/* Scenario 2
	   empty args → empty ConcurrentSet
	*/

	// ---- WHEN
	empty := kt_sets.ConcurrentUnion[string]()
	// ---- THEN
	require.True(t, empty.IsEmpty())

	/* Scenario 3
	   mixed inputs still yield ConcurrentSet
	*/

	// ---- GIVEN
	plain := kt_sets.NewSet("x")
	concurrent := kt_sets.NewConcurrentSet("y")
	// ---- WHEN
	mixed := kt_sets.ConcurrentUnion(plain, concurrent)
	mixed.Add("z")
	// ---- THEN
	require.True(t, mixed.Equals(kt_sets.NewConcurrentSet("x", "y", "z")))
	require.True(t, plain.Equals(kt_sets.NewSet("x")))
	require.True(t, concurrent.Equals(kt_sets.NewConcurrentSet("y")))
}

func TestConcurrentSetsIntersection(t *testing.T) {

	// ---- GIVEN
	cs1 := kt_sets.NewConcurrentSet("a", "b", "c")
	cs2 := kt_sets.NewConcurrentSet("c", "d", "e")

	// ---- WHEN
	inter := kt_sets.ConcurrentIntersection(cs1, cs2)
	// ---- THEN
	require.True(t, inter.Equals(kt_sets.NewConcurrentSet("c")))
	require.True(t, cs1.Equals(kt_sets.NewConcurrentSet("a", "b", "c")))
	require.True(t, cs2.Equals(kt_sets.NewConcurrentSet("c", "d", "e")))

	// ---- WHEN
	empty := kt_sets.ConcurrentIntersection[string]()
	// ---- THEN
	require.True(t, empty.IsEmpty())
}

func TestConcurrentSetsDifference(t *testing.T) {

	// ---- GIVEN
	cs1 := kt_sets.NewConcurrentSet("a", "b", "c")
	cs2 := kt_sets.NewConcurrentSet("c", "d", "e")

	// ---- WHEN
	diff := kt_sets.ConcurrentDifference(cs1, cs2)
	// ---- THEN
	require.True(t, diff.Equals(kt_sets.NewConcurrentSet("a", "b")))
	require.True(t, cs1.Equals(kt_sets.NewConcurrentSet("a", "b", "c")))
	require.True(t, cs2.Equals(kt_sets.NewConcurrentSet("c", "d", "e")))
}
