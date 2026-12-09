package aufgabe2

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CollapseRepeats erwartet einen String s und liefert einen String zurück,
// der aus s entsteht, indem jede Folge direkt aufeinanderfolgender
// gleicher Zeichen durch ein einzelnes dieser Zeichen ersetzt wird.
// Alle anderen Zeichen sollen unverändert bleiben.
func CollapseRepeats(s string) string {
	result := ""
	skipper := ""
	for _, n := range s {

		if string(n) != skipper {
			skipper = string(n)
			result = result + string(n)
		}

	}

	return result
}
