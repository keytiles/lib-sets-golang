package kt_sets

// Takes arbitrary number of ISet arguments and returns a new *Set which is the union of the given ones.
// If no sets are sent as arguments then returns an empty set.
//
// Does not modify the input sets. Result is always a plain *Set (use ConcurrentUnion for *ConcurrentSet).
func Union[T comparable](sets ...ISet[T]) *Set[T] {
	result := NewSet[T]()
	for _, s := range sets {
		if s == nil {
			continue
		}
		s.ForEach(func(e T) bool {
			result.Add(e)
			return true
		})
	}
	return result
}

// Takes arbitrary number of ISet arguments and returns a new *Set which is the intersection of the given ones.
// If no sets are sent as arguments then returns an empty set.
//
// Starts from the smallest input set (by Size) to reduce work, then keeps elements present in all others.
// If you only need a yes/no check for overlap / disjointness, prefer IsDisjoint (no clone, early exit).
//
// Does not modify the input sets. Result is always a plain *Set (use ConcurrentIntersection for *ConcurrentSet).
func Intersection[T comparable](sets ...ISet[T]) *Set[T] {
	if len(sets) == 0 {
		return NewSet[T]()
	}
	smallest := 0
	for i := 1; i < len(sets); i++ {
		if sizeOrZero(sets[i]) < sizeOrZero(sets[smallest]) {
			smallest = i
		}
	}
	if sets[smallest] == nil {
		return NewSet[T]()
	}
	result := NewSet[T]()
	sets[smallest].ForEach(func(e T) bool {
		for i, s := range sets {
			if i == smallest {
				continue
			}
			if s == nil || !s.Contains(e) {
				return true
			}
		}
		result.Add(e)
		return true
	})
	return result
}

// Returns a new *Set that is the set difference a − b (elements in a but not in b).
//
// Does not modify the input sets. Result is always a plain *Set (use ConcurrentDifference for *ConcurrentSet).
func Difference[T comparable](a, b ISet[T]) *Set[T] {
	result := NewSet[T]()
	if a == nil {
		return result
	}
	a.ForEach(func(e T) bool {
		if b == nil || !b.Contains(e) {
			result.Add(e)
		}
		return true
	})
	return result
}

// ConcurrentUnion is like Union but returns a new *ConcurrentSet.
func ConcurrentUnion[T comparable](sets ...ISet[T]) *ConcurrentSet[T] {
	return Union(sets...).ToConcurrentSet()
}

// ConcurrentIntersection is like Intersection but returns a new *ConcurrentSet.
func ConcurrentIntersection[T comparable](sets ...ISet[T]) *ConcurrentSet[T] {
	return Intersection(sets...).ToConcurrentSet()
}

// ConcurrentDifference is like Difference but returns a new *ConcurrentSet.
func ConcurrentDifference[T comparable](a, b ISet[T]) *ConcurrentSet[T] {
	return Difference(a, b).ToConcurrentSet()
}

func sizeOrZero[T comparable](s ISet[T]) int {
	if s == nil {
		return 0
	}
	return s.Size()
}
