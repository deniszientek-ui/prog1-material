package aufgabe3

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// LongestOddRun erwartet eine Liste von Zahlen und liefert die Länge der
// längsten Folge direkt aufeinanderfolgender ungerader Zahlen.
func LongestOddRun(list []int) int {
	PosOddNum := []int{}

	for l := range list {
		if list[l]%2 != 0 {
			PosOddNum = append(PosOddNum, l)
		}
	}

	counter := 1

	for n := range PosOddNum {
		if n+1 < len(PosOddNum) && PosOddNum[n] == (PosOddNum[n+1])-1 {
			counter++
		}

	}
	if len(PosOddNum) == 0 {
		counter--
	}

	return counter

}
