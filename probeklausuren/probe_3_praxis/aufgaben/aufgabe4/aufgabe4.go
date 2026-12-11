package aufgabe4

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// Interleave erwartet zwei int-Listen l1 und l2.
// Sie liefert eine Liste, die abwechselnd die Elemente aus l1 und l2 enthält,
// beginnend mit dem ersten Element von l1.
//
// Falls eine Liste länger ist als die andere, sollen ihre übrigen Elemente
// in der ursprünglichen Reihenfolge am Ende angehängt werden.
func Interleave(l1, l2 []int) []int {
	result := []int{}
	for i := 0; i < len(l1) || i < len(l2); i++ {
		if i < len(l1) {
			result = append(result, l1[i])
		}
		if i < len(l2) {
			result = append(result, l2[i])
		}
	}

	return result
}

/*
	End := true

	if len(l1) == len(l2) {

		for n := range l1 {
			result = append(result, l1[n])
			result = append(result, l2[n])
		}
	}
	if len(l1) < len(l2) {

		for n := range l2 {
			if n == len(l1) {
				l1 = l2
				End = false
			}
			result = append(result, l1[n])
			if End {
				result = append(result, l2[n])
			}
		}
	}
	if len(l1) > len(l2) {

		for m := range l1 {
			if m == len(l2) {
				l2 = l1
				End = false
			}
			result = append(result, l1[m])
			if End {
				result = append(result, l2[m])
			}
		}
	}
*/
