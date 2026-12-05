package aufgabe4

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
ZUSATZBEDINGUNG: Die Funktion muss rekursiv sein!
*/

// MaxElements erwartet zwei int-Listen und liefert eine Liste, die an jeder Position
// jeweils das größere der beiden Elemente enthält.
// Falls eine Position nur in einer Liste vorkommt, gilt dieses Element als das größere.
func MaxElements(l1, l2 []int) []int {
	ausgabe := []int{}

	if len(l1) == len(l2) {
		for n := range l1 {
			if l1[n] < l2[n] {
				ausgabe = append(ausgabe, l2[n])
			} else {
				ausgabe = append(ausgabe, l1[n])
			}
		}
	} else {
		for n := range l1 {
			if n < len(l2) {
				if l1[n] < l2[n] {
					ausgabe = append(ausgabe, l2[n])
				} else {
					ausgabe = append(ausgabe, l1[n])
				}

			} else {
				ausgabe = append(ausgabe, l1[n])
			}
		}
	}
	return ausgabe
}
