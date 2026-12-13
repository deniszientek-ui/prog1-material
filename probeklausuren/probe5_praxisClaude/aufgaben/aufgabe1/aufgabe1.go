package aufgabe1

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// LimitedPrefix erwartet eine Liste "list" von Zahlen und eine Zahl "limit".
// Alle Zahlen sind nicht negativ.
// LimitedPrefix liefert die längste Teil-Liste, mit der "list" beginnt
// und deren Summe höchstens "limit" beträgt.
func LimitedPrefix(list []int, limit int) []int {
	result := []int{}
	CurrentLimit := 0
	for _, n := range list {
		if limit == 0 && n == 0 {
			result = append(result, n)
		}
		if CurrentLimit+n > limit {
			break
		}

		if CurrentLimit < limit {
			result = append(result, n)
			CurrentLimit = CurrentLimit + n
		}
	}
	return result
}
