package aufgabe3

import "fmt"

func ExampleCountAboveAverage() {
	l1 := []int{1, 2, 3, 4, 5}
	l2 := []int{5, 5, 5}
	l3 := []int{1, 1, 1, 10}
	l4 := []int{-3, -1, 0}
	l5 := []int{-5, -4}
	l6 := []int{2, 3}
	l7 := []int{4}
	l8 := []int{}

	fmt.Println(CountAboveAverage(l1))
	fmt.Println(CountAboveAverage(l2))
	fmt.Println(CountAboveAverage(l3))
	fmt.Println(CountAboveAverage(l4))
	fmt.Println(CountAboveAverage(l5))
	fmt.Println(CountAboveAverage(l6))
	fmt.Println(CountAboveAverage(l7))
	fmt.Println(CountAboveAverage(l8))

	// Output:
	// 2
	// 0
	// 1
	// 2
	// 1
	// 1
	// 0
	// 0
}
