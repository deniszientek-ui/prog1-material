package aufgabe2

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// ExcludeStringsBetween erwartet eine Liste und zwei Strings first und last.
// Die Funktion liefert eine Liste mit allen Elementen, die nicht zwischen first und last liegen.
// first und last sollen nicht zum Ergebnis gehören.
// Falls die Liste first oder last nicht enthält, oder falls last vor first vorkommt,
// soll die leere Liste geliefert werden.
func ExcludeStringsBetween(list []string, first, last string) []string {

	Ausgabe := []string{}

	pos1 := -1
	pos2 := -1

	// Position erkennen Schleife
	for l := range list {
		if list[l] == first {
			pos1 = l
		}
		if list[l] == last {
			pos2 = l
		}
	}

	for l := range list {
		if l < pos1 {
			Ausgabe = append(Ausgabe, list[l])

		} else if l > pos2 {
			Ausgabe = append(Ausgabe, list[l])
		}
	}

	if pos1 == -1 || pos2 == -1 || pos2 < pos1 {
		return []string{}
	}

	return Ausgabe
}
