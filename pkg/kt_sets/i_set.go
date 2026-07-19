package kt_sets

import "iter"

// ISet is the shared set surface implemented by *Set and *ConcurrentSet.
type ISet[T comparable] interface {
	String() string
	Clone(capacity ...int) ISet[T]
	Size() int
	IsEmpty() bool
	AsSlice() []T
	ForEach(fn func(element T) bool)
	All() iter.Seq[T]
	Add(element T) (wasAdded bool)
	AddAll(elements ...T) (howManyWasAdded int)
	Contains(element T) (contains bool)
	ContainsAll(elements ...T) (containsAll bool)
	ContainsAny(elements ...T) (containsAny bool)
	Clear()
	Remove(element T) (wasRemoved bool)
	RemoveAll(elements ...T) (howManyWasRemoved int)
	RetainAll(elements ...T) (howManyWasRemoved int, howManyWasRetained int)
	Equals(other ISet[T]) bool
	IsSubset(other ISet[T]) bool
	IsSuperset(other ISet[T]) bool
	IsDisjoint(other ISet[T]) bool
	Subtract(other ISet[T])
	Union(other ISet[T])
	Intersect(other ISet[T])
}

// Compile-time checks that both concretes implement ISet.
var (
	_ ISet[string] = (*Set[string])(nil)
	_ ISet[string] = (*ConcurrentSet[string])(nil)
)
