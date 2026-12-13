package aufgabe3

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CountAboveAverage erwartet eine Liste von Zahlen.
// CountAboveAverage liefert die Anzahl der Elemente, die echt größer sind
// als der Durchschnitt aller Elemente der Liste.
// Der Durchschnitt ist dabei der exakte Wert, er wird nicht gerundet.
// Für die leere Liste soll 0 geliefert werden.
func CountAboveAverage(list []int) int {
	result := 0
	if len(list) == 0 {
		return result
	}
	Num := 0
	for m := range list {
		Num = Num + list[m]
	}

	var Average float64 = float64(Num) / float64(len(list))

	for _, n := range list {
		if float64(n) > Average {
			result++
		}
	}

	return result
}
