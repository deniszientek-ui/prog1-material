package card

import (
<<<<<<< HEAD
	"2026_11_27/karten/rank"
	"2026_11_27/karten/suit"
=======
	"2026_12_03/karten/rank"
	"2026_12_03/karten/suit"
>>>>>>> eb6e14945a6654dea6b4eef733af6af7e6578eba
	"fmt"
	"strings"
)

type Card struct {
	Rank rank.Rank
	Suit suit.Suit
}

func New(rank rank.Rank, suit suit.Suit) Card {
	return Card{
		Rank: rank,
		Suit: suit,
	}
}

func (c Card) Matches(other Card) bool {
	return c.Rank == other.Rank || c.Suit == other.Suit
}

// String gibt eine Darstellung der Karte als AsciiArt zurück.
func (c Card) String() string {
	lines := []string{
		"┌─────────┐",
		fmt.Sprintf("│ %-2s      │", c.Rank.String()),
		"│         │",
<<<<<<< HEAD
		fmt.Sprintf("│    %s   │", c.Suit.String()),
=======
		fmt.Sprintf("│    %s    │", c.Suit.String()),
>>>>>>> eb6e14945a6654dea6b4eef733af6af7e6578eba
		"│         │",
		fmt.Sprintf("│      %2s │", c.Rank.String()),
		"└─────────┘",
	}

	return strings.Join(lines, "\n")
}
