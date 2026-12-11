package aufgabe5

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Methode,
 * die auf dem darunter definierten Datentyp arbeitet.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// Contains prüft, ob der Punkt mit den Koordinaten x und y
// im Rechteck r liegt. Punkte auf dem Rand gehören zum Rechteck.
func (r Rect) Contains(x, y int) bool {
	result := false
	test1 := false
	test2 := false

	if x >= r.Height && x <= r.Width {
		test1 = true
	}
	if y >= r.Height && y <= r.Width {
		test2 = true
	}
	if test1 && test2 {
		result = true
	}

	return result
}

// Rect repräsentiert ein Rechteck, dessen Seiten parallel zu den Achsen liegen.
// X und Y sind die Koordinaten der linken unteren Ecke,
// Width und Height die Breite und Höhe (beide >= 0).
type Rect struct {
	X      int
	Y      int
	Width  int
	Height int
}
