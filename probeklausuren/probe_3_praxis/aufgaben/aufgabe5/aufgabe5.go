package aufgabe5

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Methode,
 * die auf dem darunter definierten Datentyp arbeitet.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// Before prüft, ob das Datum d zeitlich vor dem Datum other liegt.
// Sind beide Daten gleich, soll false geliefert werden.
func (d Date) Before(other Date) bool {
	if d.Year > other.Year {
		return false
	}
	if d.Year == other.Year && d.Month > other.Month {
		return false
	}
	if d.Year == other.Year && d.Month == other.Month && d.Day >= other.Day {
		return false
	}

	return true
}

// Date repräsentiert ein Kalenderdatum.
type Date struct {
	Day   int
	Month int
	Year  int
}
