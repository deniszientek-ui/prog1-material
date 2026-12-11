package aufgabe6

import "slices"

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// Duplicates erwartet eine int-Liste list.
// Die Funktion liefert eine int-Liste mit allen Elementen,
// die in list mehrfach vorkommen.
// Jedes dieser Elemente soll im Ergebnis nur einmal stehen,
// und zwar in der Reihenfolge ihres ersten Vorkommens in list.
func Duplicates(list []int) []int {
	result := []int{}

	for m := range list {
		for w := range list {
			if m != w && list[m] == list[w] && !slices.Contains(result, list[m]) {
				result = append(result, list[m])
			}
		}
	}

	return result
}
