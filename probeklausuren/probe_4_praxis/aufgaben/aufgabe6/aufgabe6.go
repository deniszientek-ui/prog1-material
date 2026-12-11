package aufgabe6

import "slices"

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// SameElements erwartet zwei int-Listen l1 und l2.
// Die Funktion liefert true, falls l2 eine Umordnung von l1 ist,
// falls also beide Listen dieselben Elemente gleich oft enthalten.
// Die Reihenfolge der Elemente spielt dabei keine Rolle.
func SameElements(l1, l2 []int) bool {
	result := true
	for n := range l1 {

		if !slices.Contains(l2, l1[n]) {
			return false
		}
	}
	return result
}
