package aufgabe4

import "fmt"

func ExampleInsertAll() {
	l1 := []int{1, 2, 3, 4}
	l2 := []int{8, 9}
	l3 := []int{}

	fmt.Println(InsertAll(l1, l2, 2))
	fmt.Println(InsertAll(l1, l2, 0))
	fmt.Println(InsertAll(l1, l2, 4))
	fmt.Println(InsertAll(l1, l2, 10))
	fmt.Println(InsertAll(l1, l2, -3))
	fmt.Println(InsertAll(l1, l3, 1))
	fmt.Println(InsertAll(l3, l2, 5))
	fmt.Println(InsertAll(l3, l3, 0))

	// Die Eingabelisten dürfen sich nicht verändert haben:
	fmt.Println(l1)
	fmt.Println(l2)

	// Output:
	// [1 2 8 9 3 4]
	// [8 9 1 2 3 4]
	// [1 2 3 4 8 9]
	// [1 2 3 4 8 9]
	// [8 9 1 2 3 4]
	// [1 2 3 4]
	// [8 9]
	// []
	// [1 2 3 4]
	// [8 9]
}
