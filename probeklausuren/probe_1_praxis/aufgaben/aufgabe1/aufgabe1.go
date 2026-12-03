package aufgabe1

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// ShortestAbc erwartet eine Liste von Strings und liefert
// das kürzeste Element, das mit der Buchstabenfolge "abc" beginnt.
// Liefert den leeren String, falls es kein solches Element gibt.
func ShortestAbc(list []string) string {

	element := ""

	for l := range len(list) {
		if len(list[l]) >= 3 && list[l][:3] == "abc" {

			if element == "" {
				element = list[l]

			} else if len(list[l]) < len(element) {
				element = list[l]
			}
		}
	}

	return element
}
