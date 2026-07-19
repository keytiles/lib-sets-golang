package kt_sets

// Takes arbitrary number of Sets as argument and returns a new Set which is the union of the given ones.
// If no sets are sent as arguments then returns an empty set.
//
// Does not modify the input sets. Not safe for concurrent use if any input set is mutated concurrently
// (the Set type itself is not thread-safe).
func Union[T comparable](sets ...Set[T]) Set[T] {
	if len(sets) == 0 {
		return NewSet[T]()
	}
	result := sets[0].Clone()
	for i := 1; i < len(sets); i++ {
		result.Union(sets[i])
	}
	return result
}

// Takes arbitrary number of Sets as argument and returns a new Set which is the intersection of the given ones.
// If no sets are sent as arguments then returns an empty set.
//
// Starts from the smallest input set (by Size) to reduce work, then intersects the rest.
// If you only need a yes/no check for overlap / disjointness, prefer IsDisjoint (no clone, early exit).
//
// Does not modify the input sets. Not safe for concurrent use if any input set is mutated concurrently
// (the Set type itself is not thread-safe).
func Intersection[T comparable](sets ...Set[T]) Set[T] {
	if len(sets) == 0 {
		return NewSet[T]()
	}
	// pick the smallest set as the clone base
	smallest := 0
	for i := 1; i < len(sets); i++ {
		if sets[i].Size() < sets[smallest].Size() {
			smallest = i
		}
	}
	result := sets[smallest].Clone()
	for i := 0; i < len(sets); i++ {
		if i == smallest {
			continue
		}
		result.Intersect(sets[i])
	}
	return result
}

// Returns a new Set that is the set difference a − b (elements in a but not in b).
//
// Does not modify the input sets. Not safe for concurrent use if any input set is mutated concurrently
// (the Set type itself is not thread-safe).
func Difference[T comparable](a, b Set[T]) Set[T] {
	result := a.Clone()
	result.Subtract(b)
	return result
}
