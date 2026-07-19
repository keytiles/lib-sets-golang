package main

import (
	"fmt"

	"github.com/keytiles/lib-sets-golang/v2/pkg/kt_sets"
)

func main() {

	// ---- Creating Sets
	//      You need to tell type of elements you keep there
	//      You get compiler level type safety in return

	// An empty set - containing strings
	myStringSet := kt_sets.NewSet[string]()
	// A Set of integers with initial values and capacity of 100
	myIntSet := kt_sets.NewSetWithCapacity(100, 1, 2, 3)

	// ---- Some basic operations

	// adding values
	wasAdded := myStringSet.Add("a string")                      // wasAdded = true
	wasAdded = myStringSet.Add("a string")                       // wasAdded = false
	howManyWasAdded := myStringSet.AddAll("one", "two", "three") // howManyWasAdded = 3
	howManyWasAdded = myStringSet.AddAll("one", "two", "four")   // howManyWasAdded = 1
	// removing values
	wasRemoved := myStringSet.Remove("a string")               // wasRemoved = true
	wasRemoved = myStringSet.Remove("a string")                // wasRemoved = false
	howManyWasRemoved := myStringSet.RemoveAll("one", "three") // howManyWasRemoved = 2
	howManyWasRemoved = myStringSet.RemoveAll("one", "four")   // howManyWasRemoved = 1

	// ---- What is in the Set?

	var elements []string
	elements = myStringSet.AsSlice() // elements: ["two"] (order not guaranteed)

	// or Print it? we have .String()
	fmt.Printf("myStringSet: %v\n", myStringSet.String())

	// size related operations
	stringSetSize := myStringSet.Size() // stringSetSize = 1
	if myStringSet.IsEmpty() {
		// we will NOT come here as not empty
	}

	// ---- Containment checks

	if myStringSet.Contains("two") {
		// yes we will come in here in this case...
	}
	containsAll := myStringSet.ContainsAll("one", "two", "three") // containsAll = false
	containsAny := myStringSet.ContainsAny("one", "two", "three") // containsAny = true

	// ---- Set-Set operations

	isEqual := myStringSet.Equals(kt_sets.NewSet("one", "two", "three")) // isEqual = false
	isEqual = myStringSet.Equals(kt_sets.NewSet("two"))                  // isEqual = true

	// in-place operations (modifying left hand value)
	myOtherStringSet := kt_sets.NewSet("apple", "orange")
	myStringSet.Union(myOtherStringSet)    // myStringSet changed to: ["two", "apple", "orange"]
	myStringSet.Subtract(myOtherStringSet) // myStringSet now goes back to: ["two"]

	// don't want to screw up "myStringSet"?
	// Operate on clone (Clone returns ISet; Intersect is on the interface)
	cloned := myStringSet.Clone()
	cloned.Intersect(myOtherStringSet)

	// relations
	_ = myStringSet.IsSubset(kt_sets.NewSet("two", "extra"))
	_ = myStringSet.IsDisjoint(kt_sets.NewSet("zzz"))

	// package helpers leave inputs unchanged (*Set result; Concurrent* for *ConcurrentSet)
	unionSet := kt_sets.Union(myStringSet, kt_sets.NewSet("apple", "orange"), kt_sets.NewSet("strawberry"))
	diffSet := kt_sets.Difference(unionSet, myStringSet)
	fmt.Printf("union is: %v\n", unionSet.String())
	fmt.Printf("difference is: %v\n", diffSet.String())

	// iterate without allocating a slice
	myStringSet.ForEach(func(s string) bool {
		fmt.Printf("ForEach: %s\n", s)
		return true // return false to stop early
	})
	for s := range myStringSet.All() {
		fmt.Printf("range All: %s\n", s)
	}

	// ---- ConcurrentSet (thread-safe; prefer plain Set when single-goroutine)
	shared := kt_sets.NewConcurrentSet[string]("a", "b")
	shared.Add("c")
	plainSnap := shared.ToSet()
	fromPlain := plainSnap.ToConcurrentSet()
	fmt.Printf("shared ConcurrentSet: %v\n", shared.String())
	fmt.Printf("ToSet snapshot: %v\n", plainSnap.String())
	fmt.Printf("ToConcurrentSet bridge size: %d\n", fromPlain.Size())

	fmt.Println(myIntSet)
	fmt.Println(wasAdded)
	fmt.Println(howManyWasAdded)
	fmt.Println(wasRemoved)
	fmt.Println(howManyWasRemoved)
	fmt.Println(stringSetSize)
	fmt.Println(elements)
	fmt.Println(isEqual)
	fmt.Println(containsAll)
	fmt.Println(containsAny)
	fmt.Println(cloned)
}
