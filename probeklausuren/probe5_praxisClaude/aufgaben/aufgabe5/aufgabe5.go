package aufgabe5

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Methode,
 * die auf dem darunter definierten Datentyp arbeitet.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// Add erhöht den Bestand des Artikels mit dem Namen name um count.
// Gibt es im Lager s noch keinen Eintrag mit diesem Namen, wird am Ende
// von s.Items ein neuer Eintrag mit dem Namen name und dem Bestand count
// angefügt. count ist immer größer als 0.
func (s *Stock) Add(name string, count int) {
	for i := range s.Items {
		if s.Items[i].Name == name {
			s.Items[i].Count += count
			return
		}
	}
	s.Items = append(s.Items, Item{Name: name, Count: count})
}

// Item repräsentiert einen Artikel mit seinem Bestand.
type Item struct {
	Name  string
	Count int
}

// Stock repräsentiert ein Lager, in dem jeder Artikelname höchstens einmal vorkommt.
type Stock struct {
	Items []Item
}
