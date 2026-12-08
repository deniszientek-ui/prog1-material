package aufgabe4

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// ElementSums erwartet zwei int-Listen l1 und l2.
// Sie liefert eine Liste, die an jeder Position
// jeweils die Summe der beiden Elemente enthält.
//
// Annahmen für die Berechnung:
// Falls eine Liste kürzer ist als die andere, soll für die Berechnung der
// hinteren Werte ihr letztes Element verwendet werden.
// Für leere Listen soll für die Berechnung ggf. 0 verwendet werden.
func ElementSums(l1, l2 []int) []int {
	ausgabe := []int{}

	if l1 == nil || l2 == nil {
		return ausgabe
	}

	// Trick: Sicherstellen, dass l1 immer die längere Liste ist
	if len(l2) > len(l1) {
		l1, l2 = l2, l1
	}

	Position := 0

	for m, n := range l1 {
		if m < len(l2) {
			ausgabe = append(ausgabe, n+l2[m])
			Position = l2[m]
		} else {
			ausgabe = append(ausgabe, n+Position)

		}
	}

	return ausgabe
}

/*
	} else {

		for m, n := range l2 {
			if m < len(l1) {
				ausgabe = append(ausgabe, n+l1[m])
				Position = l1[m]
			} else {
				ausgabe = append(ausgabe, n+Position)

			}
		}
	}
*/
