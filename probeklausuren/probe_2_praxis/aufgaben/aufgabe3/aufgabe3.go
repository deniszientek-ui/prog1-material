package aufgabe3

import "math"

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CountSquares erwartet eine Liste von Zahlen.
// CountSquares liefert die Anzahl der Quadratzahlen in der Liste.
func CountSquares(list []int) int {
	counter := 0

	if list == nil {
		return 0
	}

	for _, n := range list {
		if math.Sqrt(float64(n))*math.Sqrt(float64(n)) == float64(n) {
			counter++
		}
	}

	return counter
}
