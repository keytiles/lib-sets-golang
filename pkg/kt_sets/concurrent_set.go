package kt_sets

import (
	"fmt"
	"iter"
	"strings"
	"sync"
)

// ConcurrentSet is a thread-safe set of comparable elements.
// It wraps an internal Set with an RWMutex. Prefer plain Set when only one
// goroutine mutates the collection — ConcurrentSet pays for locking on every call.
//
// Constructors return a pointer: copying a ConcurrentSet would copy the mutex
// and is unsafe.
//
// ForEach and All take a membership snapshot under the lock, then invoke the
// callback / yield outside the lock so re-entrant calls on the same instance
// cannot deadlock.
type ConcurrentSet[T comparable] struct {
	mu  sync.RWMutex
	set Set[T]
}

// Creates a new ConcurrentSet — optionally with the given initial content.
func NewConcurrentSet[T comparable](elements ...T) *ConcurrentSet[T] {
	return &ConcurrentSet[T]{set: NewSet(elements...)}
}

// Creates a new ConcurrentSet with initial capacity — optionally with initial content.
// Negative capacity is clamped to 0 (same as NewSetWithCapacity).
func NewConcurrentSetWithCapacity[T comparable](capacity int, elements ...T) *ConcurrentSet[T] {
	return &ConcurrentSet[T]{set: NewSetWithCapacity(capacity, elements...)}
}

// Returns a string representation of this ConcurrentSet.
func (c *ConcurrentSet[T]) String() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	strs := make([]string, c.set.Size())
	i := 0
	for element := range c.set._map {
		strs[i] = fmt.Sprintf("%+v", element)
		i++
	}
	return fmt.Sprintf("ktsets.ConcurrentSet {%v}", strings.Join(strs, ", "))
}

// Returns an independent ConcurrentSet with the same membership (shallow element copy).
func (c *ConcurrentSet[T]) Clone() *ConcurrentSet[T] {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return &ConcurrentSet[T]{set: c.set.Clone()}
}

// Returns an independent plain Set snapshot of current membership.
// Later mutations of this ConcurrentSet do not affect the returned Set.
func (c *ConcurrentSet[T]) ToSet() Set[T] {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.set.Clone()
}

// Returns the number of elements.
func (c *ConcurrentSet[T]) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.set.Size()
}

// Returns true if there are no elements.
func (c *ConcurrentSet[T]) IsEmpty() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.set.IsEmpty()
}

// Returns all elements as a new slice. Order is not guaranteed.
func (c *ConcurrentSet[T]) AsSlice() []T {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.set.AsSlice()
}

// Calls fn for each element from a snapshot taken under the lock.
// The lock is not held while fn runs, so fn may safely call back into this set.
// If fn returns false, iteration stops early. Order is not guaranteed.
func (c *ConcurrentSet[T]) ForEach(fn func(element T) bool) {
	c.mu.RLock()
	snap := c.set.AsSlice()
	c.mu.RUnlock()
	for _, element := range snap {
		if !fn(element) {
			return
		}
	}
}

// Returns an iterator over a membership snapshot taken under the lock.
// The lock is not held while yielding, so the loop body may re-enter this set.
// Order is not guaranteed.
func (c *ConcurrentSet[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		c.mu.RLock()
		snap := c.set.AsSlice()
		c.mu.RUnlock()
		for _, element := range snap {
			if !yield(element) {
				return
			}
		}
	}
}

// Adds an element — true if newly added, false if already present.
func (c *ConcurrentSet[T]) Add(element T) (wasAdded bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.set.Add(element)
}

// Adds all given elements — returns how many were newly added.
func (c *ConcurrentSet[T]) AddAll(elements ...T) (howManyWasAdded int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.set.AddAll(elements...)
}

// Tells if the given element is present.
func (c *ConcurrentSet[T]) Contains(element T) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.set.Contains(element)
}

// Tells if all listed elements are present.
func (c *ConcurrentSet[T]) ContainsAll(elements ...T) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.set.ContainsAll(elements...)
}

// Tells if any of the listed elements is present.
func (c *ConcurrentSet[T]) ContainsAny(elements ...T) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.set.ContainsAny(elements...)
}

// Removes all elements (keeps backing map / capacity for reuse).
func (c *ConcurrentSet[T]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.set.Clear()
}

// Removes the given element — true if it was present and removed.
func (c *ConcurrentSet[T]) Remove(element T) (wasRemoved bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.set.Remove(element)
}

// Removes all specified elements — returns how many were removed.
func (c *ConcurrentSet[T]) RemoveAll(elements ...T) (howManyWasRemoved int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.set.RemoveAll(elements...)
}

// Keeps only elements present in the given list.
func (c *ConcurrentSet[T]) RetainAll(elements ...T) (howManyWasRemoved int, howManyWasRetained int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.set.RetainAll(elements...)
}

// Deprecated: use RetainAll.
func (c *ConcurrentSet[T]) RetainsAll(elements ...T) (howManyWasRemoved int, howManyWasRetained int) {
	return c.RetainAll(elements...)
}

// Tells if this ConcurrentSet has the same membership as other.
func (c *ConcurrentSet[T]) Equals(other *ConcurrentSet[T]) bool {
	if c == other {
		return true
	}
	if other == nil {
		return c.IsEmpty()
	}
	// Snapshot other first so we never hold two ConcurrentSet locks at once.
	otherSnap := other.ToSet()
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.set.Equals(otherSnap)
}

// Returns true if every element of this set is also in other (this ⊆ other).
func (c *ConcurrentSet[T]) IsSubset(other *ConcurrentSet[T]) bool {
	if other == nil {
		return c.IsEmpty()
	}
	otherSnap := other.ToSet()
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.set.IsSubset(otherSnap)
}

// Returns true if every element of other is also in this set (this ⊇ other).
func (c *ConcurrentSet[T]) IsSuperset(other *ConcurrentSet[T]) bool {
	if other == nil {
		return true
	}
	otherSnap := other.ToSet()
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.set.IsSuperset(otherSnap)
}

// Returns true if this set and other share no elements.
func (c *ConcurrentSet[T]) IsDisjoint(other *ConcurrentSet[T]) bool {
	if other == nil {
		return true
	}
	otherSnap := other.ToSet()
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.set.IsDisjoint(otherSnap)
}

// Becomes the union with other (in place). other is left unchanged.
// Uses a snapshot of other so locks are never held on two ConcurrentSets at once.
func (c *ConcurrentSet[T]) Union(other *ConcurrentSet[T]) {
	if other == nil || c == other {
		return
	}
	otherSnap := other.ToSet()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.set.Union(otherSnap)
}

// Becomes the intersection with other (in place). other is left unchanged.
func (c *ConcurrentSet[T]) Intersect(other *ConcurrentSet[T]) {
	if other == nil {
		c.Clear()
		return
	}
	if c == other {
		return
	}
	otherSnap := other.ToSet()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.set.Intersect(otherSnap)
}

// Removes all elements of other from this set (in place). other is left unchanged.
func (c *ConcurrentSet[T]) Subtract(other *ConcurrentSet[T]) {
	if other == nil {
		return
	}
	if c == other {
		// Subtracting self clears membership (same as Set algebra).
		c.mu.Lock()
		defer c.mu.Unlock()
		c.set.Clear()
		return
	}
	otherSnap := other.ToSet()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.set.Subtract(otherSnap)
}
