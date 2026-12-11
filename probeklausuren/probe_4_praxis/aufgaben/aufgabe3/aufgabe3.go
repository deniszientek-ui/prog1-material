package aufgabe3

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CountPeaks erwartet eine Liste von Zahlen.
// CountPeaks liefert die Anzahl der Gipfel in der Liste.
// Ein Gipfel ist ein Element, das einen linken und einen rechten Nachbarn hat
// und größer als beide Nachbarn ist.
// Das erste und das letzte Element sind also nie Gipfel.
func CountPeaks(list []int) int {
	result := 0
	if len(list) <= 2 {
		return 0
	}

	for m := range list {

		if m == len(list)-2 {
			return result
		}

		if list[m+1] > list[m] && list[m+1] > list[m+2] {

			result++
		}
	}
	return result
}
