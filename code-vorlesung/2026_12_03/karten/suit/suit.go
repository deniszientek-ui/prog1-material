package suit

// Suit repräsentiert die Farbe einer Spielkarte.
type Suit int

const (
	Karo Suit = iota
	Herz
	Pik
	Kreuz
)

func (s Suit) String() string {
<<<<<<< HEAD
	symbols := []string{"♦", "❤", "♠", "♣"}
=======
	symbols := [4]string{"♦", "❤", "♠", "♣"}
>>>>>>> eb6e14945a6654dea6b4eef733af6af7e6578eba

	return symbols[s]
}
