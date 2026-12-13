package aufgabe4

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// InsertAll erwartet zwei int-Listen list und extra sowie eine Position pos.
// Sie liefert eine neue Liste, in der alle Elemente von extra
// direkt vor dem Element stehen, das in list an der Position pos steht.
//
// Ist pos kleiner als 0, werden die Elemente von extra am Anfang eingefügt.
// Ist pos größer oder gleich der Länge von list, werden sie am Ende angehängt.
// Die Listen list und extra dürfen dabei nicht verändert werden.
func InsertAll(list, extra []int, pos int) []int {
	if pos < 0 {
		pos = 0 // negative Position → am Anfang einfügen
	}
	result := []int{}
	for n, m := range list {
		if n == pos {
			for _, w := range extra {
				result = append(result, w)
			}
		}
		result = append(result, m)
	}
	if pos >= len(list) {
		result = append(result, extra...) // Position hinter der Liste → am Ende anhängen
	}
	return result
}
