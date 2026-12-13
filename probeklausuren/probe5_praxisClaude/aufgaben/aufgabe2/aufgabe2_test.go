package aufgabe2

import "fmt"

func ExampleGroupDigits() {

	fmt.Println(GroupDigits("7"))
	fmt.Println(GroupDigits("42"))
	fmt.Println(GroupDigits("999"))
	fmt.Println(GroupDigits("1000"))
	fmt.Println(GroupDigits("123456"))
	fmt.Println(GroupDigits("1234567"))
	fmt.Println(GroupDigits("1000000000"))
	fmt.Println(GroupDigits(""))

	// Output:
	// 7
	// 42
	// 999
	// 1.000
	// 123.456
	// 1.234.567
	// 1.000.000.000
	//
}
