package aufgabe6

import "fmt"

func ExampleMostFrequent() {
	l1 := []string{"a", "b", "a", "c", "a"}
	l2 := []string{"x", "y", "y"}
	l3 := []string{"b", "a", "a", "b"}
	l4 := []string{"c", "b", "a"}
	l5 := []string{"z", "a", "b", "b", "a", "c"}
	l6 := []string{"Go", "go", "go", "x", "x", "x"}
	l7 := []string{"x"}
	l8 := []string{}

	fmt.Println(MostFrequent(l1))
	fmt.Println(MostFrequent(l2))
	fmt.Println(MostFrequent(l3))
	fmt.Println(MostFrequent(l4))
	fmt.Println(MostFrequent(l5))
	fmt.Println(MostFrequent(l6))
	fmt.Println(MostFrequent(l7))
	fmt.Println(MostFrequent(l8))

	// Output:
	// a
	// y
	// b
	// c
	// a
	// x
	// x
	//
}
