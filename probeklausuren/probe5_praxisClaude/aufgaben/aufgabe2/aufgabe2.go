package aufgabe2

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// GroupDigits erwartet einen String s, der nur aus Ziffern besteht.
// GroupDigits liefert s zurück, wobei die Ziffern von rechts nach links
// in Dreiergruppen eingeteilt werden, die durch einen Punkt
// (als Tausendertrennzeichen) voneinander getrennt sind.
// Die vorderste Gruppe darf weniger als drei Ziffern haben.
// Am Anfang des Ergebnisses steht nie ein Punkt.
func GroupDigits(s string) string {
	result := ""
	for i := 0; i < len(s); i++ {

		if (len(s)-i)%3 == 0 && i != 0 {
			result += "." + string(s[i])

		} else {
			result += string(s[i])
		}
	}
	return result
}
