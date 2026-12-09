package aufgabe1

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// EvenSuffix erwartet eine Liste "list" von Zahlen und liefert
// die längste Teil-Liste, mit der "list" endet und die nur gerade Zahlen enthält.
func EvenSuffix(list []int) []int {
	result := []int{}
	Position := len(list)

	for n := range list {
		if list[len(list)-n-1]%2 == 0 {
			Position = len(list) - n - 1
		} else {
			break
		}
	}

	for m := range list {
		if m >= Position {
			result = append(result, list[m])
		}
	}

	return result
}
