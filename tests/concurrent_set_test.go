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
