package aufgabe1

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// AscendingPrefix erwartet eine Liste "list" von Zahlen und liefert
// die längste Teil-Liste, mit der "list" beginnt und die streng
// aufsteigend sortiert ist, in der also jedes Element größer
// als sein Vorgänger ist.
func AscendingPrefix(list []int) []int {
	result := []int{}
	if len(list) == 0 {
		return result
	}

	for m := range list {
		if m == len(list)-1 || list[m] >= list[m+1] {
			result = append(result, list[m])
			break
		}
		result = append(result, list[m])
	}
	return result
}
