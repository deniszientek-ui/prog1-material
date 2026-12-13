package aufgabe5

import "fmt"

func ExampleStock_Add() {
	s := Stock{}
	s.Add("Apfel", 5)
	s.Add("Birne", 2)
	s.Add("Apfel", 3)
	fmt.Println(s.Items)

	s.Add("Kiwi", 1)
	s.Add("Birne", 10)
	s.Add("Apfel", 1)
	fmt.Println(s.Items)

	t := Stock{[]Item{{"Brot", 4}}}
	t.Add("Brot", 1)
	t.Add("Milch", 6)
	fmt.Println(t.Items)

	fmt.Println(len(s.Items), len(t.Items))

	// Output:
	// [{Apfel 8} {Birne 2}]
	// [{Apfel 9} {Birne 12} {Kiwi 1}]
	// [{Brot 5} {Milch 6}]
	// 3 2
}
