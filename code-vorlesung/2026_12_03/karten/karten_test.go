package karten

import (
<<<<<<< HEAD
	"2026_11_27/karten/rank"
	"2026_11_27/karten/suit"
=======
	"2026_12_03/karten/rank"
	"2026_12_03/karten/suit"
>>>>>>> eb6e14945a6654dea6b4eef733af6af7e6578eba
	"fmt"
)

func Example() {
	kreuz := suit.Kreuz
	dame := rank.Dame

	fmt.Println(kreuz)
	fmt.Println(dame)

	// Output:
	// ♣
	// D
}
