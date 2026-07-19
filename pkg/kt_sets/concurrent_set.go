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
//
// *ConcurrentSet implements ISet.
type ConcurrentSet[T comparable] struct {
	mu  sync.RWMutex
	set Set[T]
}

// Creates a new ConcurrentSet — optionally with the given initial content.
func NewConcurrentSet[T comparable](elements ...T) *ConcurrentSet[T] {
	return &ConcurrentSet[T]{set: *NewSet(elements...)}
}

// Creates a new ConcurrentSet with initial capacity — optionally with initial content.
// Negative capacity is clamped to 0 (same as NewSetWithCapacity).
func NewConcurrentSetWithCapacity[T comparable](capacity int, elements ...T) *ConcurrentSet[T] {
	return &ConcurrentSet[T]{set: *NewSetWithCapacity(capacity, elements...)}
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

// Returns an independent ConcurrentSet with the same membership as ISet (shallow element copy).
// Optional capacity is applied like Set.Clone.
func (c *ConcurrentSet[T]) Clone(capacity ...int) ISet[T] {
	c.mu.RLock()
	defer c.mu.RUnlock()
	cloned := (&c.set).cloneSet(capacity...)
	return &ConcurrentSet[T]{set: cloned}
}

// Returns an independent plain *Set snapshot of current membership.
// Later mutations of this ConcurrentSet do not affect the returned Set.
func (c *ConcurrentSet[T]) ToSet() *Set[T] {
	c.mu.RLock()
	defer c.mu.RUnlock()
	cloned := (&c.set).cloneSet()
	return &cloned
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
func (c *ConcurrentSet[T]) Contains(element T) (contains bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.set.Contains(element)
}

// Tells if all listed elements are present.
func (c *ConcurrentSet[T]) ContainsAll(elements ...T) (containsAll bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.set.ContainsAll(elements...)
}

// Tells if any of the listed elements is present.
func (c *ConcurrentSet[T]) ContainsAny(elements ...T) (containsAny bool) {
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
func (c *ConcurrentSet[T]) Equals(other ISet[T]) bool {
	if other == nil {
		return c.IsEmpty()
	}
	if o, ok := other.(*ConcurrentSet[T]); ok && c == o {
		return true
	}
	if c.Size() != other.Size() {
		return false
	}
	ok := true
	c.ForEach(func(e T) bool {
		if !other.Contains(e) {
			ok = false
			return false
		}
		return true
	})
	return ok
}

// Returns true if every element of this set is also in other (this ⊆ other).
func (c *ConcurrentSet[T]) IsSubset(other ISet[T]) bool {
	if other == nil {
		return c.IsEmpty()
	}
	ok := true
	c.ForEach(func(e T) bool {
		if !other.Contains(e) {
			ok = false
			return false
		}
		return true
	})
	return ok
}

// Returns true if every element of other is also in this set (this ⊇ other).
func (c *ConcurrentSet[T]) IsSuperset(other ISet[T]) bool {
	if other == nil {
		return true
	}
	return other.IsSubset(c)
}

// Returns true if this set and other share no elements.
func (c *ConcurrentSet[T]) IsDisjoint(other ISet[T]) bool {
	if other == nil {
		return true
	}
	if c.Size() <= other.Size() {
		ok := true
		c.ForEach(func(e T) bool {
			if other.Contains(e) {
				ok = false
				return false
			}
			return true
		})
		return ok
	}
	ok := true
	other.ForEach(func(e T) bool {
		if c.Contains(e) {
			ok = false
			return false
		}
		return true
	})
	return ok
}

// Becomes the union with other (in place). other is left unchanged.
// Snapshots other first so locks are never held on two ConcurrentSets at once.
func (c *ConcurrentSet[T]) Union(other ISet[T]) {
	if other == nil {
		return
	}
	if o, ok := other.(*ConcurrentSet[T]); ok && c == o {
		return
	}
	snap := other.AsSlice()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.set.AddAll(snap...)
}

// Becomes the intersection with other (in place). other is left unchanged.
func (c *ConcurrentSet[T]) Intersect(other ISet[T]) {
	if other == nil {
		c.Clear()
		return
	}
	if o, ok := other.(*ConcurrentSet[T]); ok && c == o {
		return
	}
	snap := other.AsSlice()
	keep := NewSet[T](snap...)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.set.Intersect(keep)
}

// Removes all elements of other from this set (in place). other is left unchanged.
func (c *ConcurrentSet[T]) Subtract(other ISet[T]) {
	if other == nil {
		return
	}
	if o, ok := other.(*ConcurrentSet[T]); ok && c == o {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.set.Clear()
		return
	}
	snap := other.AsSlice()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.set.RemoveAll(snap...)
}
