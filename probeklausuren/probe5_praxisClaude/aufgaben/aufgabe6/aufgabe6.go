package aufgabe6

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// MostFrequent erwartet eine Liste von Strings.
// MostFrequent liefert das Element, das am häufigsten in der Liste vorkommt.
// Kommen mehrere Elemente gleich oft vor, soll von diesen das Element
// geliefert werden, das in der Liste am weitesten vorne steht.
// Für die leere Liste soll der leere String geliefert werden.
func MostFrequent(list []string) string {
	result := ""
	counts := map[string]int{}
	for _, s := range list {
		counts[s]++
	}

	best := 0
	for _, s := range list {
		if counts[s] > best {
			best = counts[s]
			result = s
		}
	}
	return result
}
