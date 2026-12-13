package aufgabe1

import "fmt"

func ExampleLimitedPrefix() {
	l1 := []int{3, 1, 4, 1, 5, 9, 2, 6}
	l2 := []int{0, 0, 5, 0}
	l3 := []int{2, 3, 5}
	l4 := []int{}

	fmt.Println(LimitedPrefix(l1, 10))
	fmt.Println(LimitedPrefix(l1, 3))
	fmt.Println(LimitedPrefix(l1, 2))
	fmt.Println(LimitedPrefix(l1, 100))
	fmt.Println(LimitedPrefix(l2, 4))
	fmt.Println(LimitedPrefix(l2, 0))
	fmt.Println(LimitedPrefix(l3, 10))
	fmt.Println(LimitedPrefix(l3, 9))
	fmt.Println(LimitedPrefix(l3, 0))
	fmt.Println(LimitedPrefix(l4, 5))

	// Output:
	// [3 1 4 1]
	// [3]
	// []
	// [3 1 4 1 5 9 2 6]
	// [0 0]
	// [0 0]
	// [2 3 5]
	// [2 3]
	// []
	// []
}
