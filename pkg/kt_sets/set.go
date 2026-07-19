package kt_sets

import (
	"fmt"
	"iter"
	"strings"
)

// Set represents a set of elements. It behaves like set in Math :-) You can put in and remove elements but it is guarateed that
// an element is member of the Set only once - does not matter how many times you put in the same element.
//
// Please note that a Set is always a Set of a specific type of elements. You can not mix types you put into a Set. Therefore
// when you create a Set you need to tell at that moment of init what type of elements the Set will contain
//
// Mutating methods use pointer receivers and lazy-init the internal map, so a zero-value Set is safe to write to
// (e.g. var s Set[string]; s.Add("x")).
//
// Clear removes all elements but keeps the backing map (and its capacity) for reuse.
//
// **IMPORTANT!** This Set implementation is not thread safe! It is your responsibility to take care of synchronization...
type Set[T comparable] struct {
	// This internal map represents if a value is present in the set or not but this info stays in the key only.
	// We use empty struct here as value (not map[T]bool which would be obvious choice logically) because struct{} is size 0 so
	// we avoid storing a useless bool per key, and _, ok := lookup cannot be confused with a false value that still leaves the key present.
	_map map[T]struct{}
}

// Allocates the backing map if this Set is still zero-value (nil map).
func (s *Set[T]) ensureMap() {
	if s._map == nil {
		s._map = make(map[T]struct{})
	}
}

// Creates a new Set - optionally with the given initial content
func NewSet[T comparable](elements ...T) Set[T] {
	s := Set[T]{_map: make(map[T]struct{}, len(elements))}
	if len(elements) > 0 {
		s.AddAll(elements...)
	}
	return s
}

// Creates a new Set with initial capacity - optionally with the given initial content.
// Negative capacity is clamped to 0.
func NewSetWithCapacity[T comparable](capacity int, elements ...T) Set[T] {
	if capacity < 0 {
		capacity = 0
	}
	s := Set[T]{_map: make(map[T]struct{}, capacity)}
	if len(elements) > 0 {
		s.AddAll(elements...)
	}
	return s
}

// Returns a string representation of this Set
// If you placed complex objects in the map then result might look funny.. :-) but works
func (s Set[T]) String() string {
	strs := make([]string, s.Size())
	i := 0
	for element := range s._map {
		strs[i] = fmt.Sprintf("%+v", element)
		i++
	}
	return fmt.Sprintf("ktsets.Set {%v}", strings.Join(strs, ", "))
}

// Returns a clone of this Set.
// Optionally, you can pass in a desired capacity of the clone (obviously, if its smaller than will be corrected). If you pass in more
// arguments than one only the first one is used so no point to do that.
// Negative capacity is clamped to 0.
// PLEASE NOTE! This method is not doing deep-cloning!
func (s Set[T]) Clone(capacity ...int) Set[T] {
	cloneLen := len(s._map)
	if len(capacity) > 0 {
		c := capacity[0]
		if c < 0 {
			c = 0
		}
		if c > cloneLen {
			cloneLen = c
		}
	}
	contentClone := make(map[T]struct{}, cloneLen)
	for k := range s._map {
		contentClone[k] = struct{}{}
	}
	return Set[T]{_map: contentClone}
}

// Returns a new ConcurrentSet with the same membership (shallow element copy).
// The original Set is left unchanged and remains not thread-safe.
func (s Set[T]) ToConcurrentSet() *ConcurrentSet[T] {
	return &ConcurrentSet[T]{set: s.Clone()}
}

// Returns the number of elements in the Set.
func (s Set[T]) Size() int {
	return len(s._map)
}

// Returns true if the Set has no elements.
func (s Set[T]) IsEmpty() bool {
	return len(s._map) == 0
}

// Returns all elements as a new slice. Order is not guaranteed.
// Prefer All / ForEach when you only need to iterate (no slice allocation).
func (s Set[T]) AsSlice() []T {
	elements := make([]T, 0, len(s._map))
	for key := range s._map {
		elements = append(elements, key)
	}
	return elements
}

// Calls fn for each element. If fn returns false, iteration stops early.
// Order is not guaranteed.
func (s Set[T]) ForEach(fn func(element T) bool) {
	for element := range s._map {
		if !fn(element) {
			return
		}
	}
}

// Returns an iterator over the elements of this Set. Order is not guaranteed.
// Suitable for: for element := range set.All() { ... }
// Prefer this over AsSlice when you do not need a materialized []T.
func (s Set[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for element := range s._map {
			if !yield(element) {
				return
			}
		}
	}
}

// Adds an element to this set - return true if it was really added or false if it was already in the set so not added
func (s *Set[T]) Add(element T) (wasAdded bool) {
	s.ensureMap()
	if _, exists := s._map[element]; exists {
		return
	}
	s._map[element] = struct{}{}
	wasAdded = true
	return
}

// Adds all given elements to this Set
func (s *Set[T]) AddAll(elements ...T) (howManyWasAdded int) {
	for _, element := range elements {
		if s.Add(element) {
			howManyWasAdded++
		}
	}
	return
}

// Tells if the given element is in the set or not
func (s Set[T]) Contains(element T) (contains bool) {
	_, contains = s._map[element]
	return
}

// Tells if all listed elements are in the Set
func (s Set[T]) ContainsAll(elements ...T) (containsAll bool) {
	containsAll = false
	for _, element := range elements {
		if !s.Contains(element) {
			return
		}

	}
	containsAll = true
	return
}

// Tells if any of the listed elements is in the Set
func (s Set[T]) ContainsAny(elements ...T) (containsAny bool) {
	containsAny = true
	for _, element := range elements {
		if s.Contains(element) {
			return
		}
	}
	containsAny = false
	return
}

// Makes the Set empty (keeps the backing map / capacity for reuse)
func (s *Set[T]) Clear() {
	for k := range s._map {
		delete(s._map, k)
	}
}

// Removes the given element from the Set - returns TRUE if element was in the Set so really removed
func (s *Set[T]) Remove(element T) (wasRemoved bool) {
	_, wasRemoved = s._map[element]
	delete(s._map, element)
	return
}

// Removes all specified elements from the Set
func (s *Set[T]) RemoveAll(elements ...T) (howManyWasRemoved int) {
	for _, element := range elements {
		if s.Remove(element) {
			howManyWasRemoved++
		}
	}
	return
}

// Keeps only those elements in the Set which are present in the given slice - removes everything else.
func (s *Set[T]) RetainAll(elements ...T) (howManyWasRemoved int, howManyWasRetained int) {
	keep := NewSet[T](elements...)
	for element := range s._map {
		if !keep.Contains(element) {
			delete(s._map, element)
			howManyWasRemoved++
		} else {
			howManyWasRetained++
		}
	}
	return
}

// Deprecated: use RetainAll.
func (s *Set[T]) RetainsAll(elements ...T) (howManyWasRemoved int, howManyWasRetained int) {
	return s.RetainAll(elements...)
}

// Tells if this Set contains the same elements as the Other.
// A nil backing map and an empty map are treated as equal (zero-value Set equals NewSet()).
func (s Set[T]) Equals(other Set[T]) bool {
	if len(s._map) != len(other._map) {
		return false
	}
	for k := range s._map {
		if _, ok := other._map[k]; !ok {
			return false
		}
	}
	return true
}

// Returns true if every element of this Set is also in other (this ⊆ other).
func (s Set[T]) IsSubset(other Set[T]) bool {
	for element := range s._map {
		if _, ok := other._map[element]; !ok {
			return false
		}
	}
	return true
}

// Returns true if every element of other is also in this Set (this ⊇ other).
func (s Set[T]) IsSuperset(other Set[T]) bool {
	return other.IsSubset(s)
}

// Returns true if this Set and other share no elements.
// Prefer this over building an intersection and checking IsEmpty / Size == 0:
// it does not allocate or mutate, and can stop at the first shared element.
// See also: Intersect, package Intersection.
func (s Set[T]) IsDisjoint(other Set[T]) bool {
	// iterate the smaller set for fewer lookups
	a, b := s, other
	if len(a._map) > len(b._map) {
		a, b = b, a
	}
	for element := range a._map {
		if _, ok := b._map[element]; ok {
			return false
		}
	}
	return true
}

// Subtracts the given Set from this Set
func (s *Set[T]) Subtract(other Set[T]) {
	for element := range other._map {
		s.Remove(element)
	}
}

// This Set will become the Union with the given Set
func (s *Set[T]) Union(other Set[T]) {
	s.ensureMap()
	for element := range other._map {
		s._map[element] = struct{}{}
	}
}

// This Set will become the intersection with the given Set.
// If you only need to know whether the sets overlap (or are disjoint), use IsDisjoint instead —
// cheaper and non-mutating.
// See also: package Intersection, IsDisjoint.
func (s *Set[T]) Intersect(other Set[T]) {
	for element := range s._map {
		if _, ok := other._map[element]; !ok {
			delete(s._map, element)
		}
	}
}
