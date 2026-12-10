package aufgabe3

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CountPalindromes erwartet eine Liste von Strings.
// CountPalindromes liefert die Anzahl der Palindrome in der Liste,
// also der Strings, die vorwärts und rückwärts gelesen gleich sind.
// Groß- und Kleinschreibung wird dabei unterschieden.
// Der leere String gilt ebenfalls als Palindrom.
func CountPalindromes(list []string) int {
	result := 0
	for _, n := range list {
		// Wenn n ein Palindrom ist
		if IsPalindrome(n) {

			result++
		}
	}
	return result
}

func IsPalindrome(n string) bool {
	for m := range n {
		if n[m] != n[len(n)-1-m] {
			return false
		}
	}
	return true
}
