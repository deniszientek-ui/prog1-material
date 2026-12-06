package aufgabe6

import "slices"

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// SymmetricDifference erwartet zwei int-Listen l1 und l2.
// Die Funktion liefert eine int-Liste mit den Elementen,
// die in einer, aber nicht in beiden Listen vorhanden sind.
//
// Die Elemente kommen dabei in der gleichen Reihenfolge vor, wie in den
// Ursprungslisten, mehrfach vorkommende Elemente werden entsprechend wiederholt.
// Die Elemente aus l1 kommen vor denen aus l2 in der Ergebnisliste vor.
func SymmetricDifference(l1, l2 []int) []int {
	caache := []int{}
	caache2 := []int{}
	ausgabe := []int{}

	for n := range l1 {

		if n < len(l2) {

			for m := range l2 {

				if l1[n] == l2[m] {
					caache = append(caache, l1[n])
				}
			}
		}
	}
	caache2 = append(l1, l2...)

	// Diffrenz in die ausgabe Laden
	for _, wert := range caache2 {
		if !slices.Contains(caache, wert) {
			ausgabe = append(ausgabe, wert)
		}
	}

	return ausgabe
}
