package aufgabe2

import "unicode"

/* AUFGABENSTELLUNG: Vervollständigen Sie unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// FilterDigits erwartet einen String s und liefert einen String zurück,
// der aus s entsteht, indem alle Ziffern entfernt werden.
// Alle anderen Zeichen sollen unverändert bleiben.
func FilterDigits(s string) string {
	ausgabe := ""

	for _, n := range s {
		if unicode.IsLetter(n) {
			ausgabe += string(n)
		}
	}

	return ausgabe
}
