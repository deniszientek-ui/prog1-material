package aufgabe5

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * die auf dem darunter definierten Datentyp arbeitet.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// ReplaceEn sucht in der Liste nach dem Eintrag für
// de und ersetzt dessen En-Wert mit dem gegebenen en.
// Gibt es mehrere solche Einträge, soll nur der erste ersetzt werden.
func ReplaceEn(dict []Entry, de, en string) {
	skip := ""
	for m := range dict {
		if de == dict[m].De && de != skip {
			dict[m].En = en
			skip = de
		}
	}
}

// Entry repräsentiert einen Eintrag in einem Wörterbuch
type Entry struct {
	De string
	En string
}
