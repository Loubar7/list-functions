package exercises

// Digits erwartet einen Code wie `"978-3-16-148410-0"` und liefert
// die Liste seiner Ziffern als Zahlen. Ein `X`, die Prüfziffer `10`
// einer ISBN-10, wird zu `10`. Alle anderen Zeichen, z.B. Bindestriche
// und Leerzeichen, werden übersprungen.
//
// TODO
func Digits(code string) []int {
	i := 0
	ISBN := []int{}
	faktor := 10
	summe := 0
	prüfziffer := 0
	if len(code) == 0 {
		return ISBN
	}
	for i < len(code) {
		if code[i] >= '0' && code[i] <= '9' {
			ISBN = append(ISBN, int(code[i])-'0')
		}
		i++
	}
	if code[len(code)-1] < '0' || code[len(code)-1] > '9' {
		if code[len(code)-1] == 'X' {
			ISBN = append(ISBN, 10)
		} else if code[len(code)-1] == 'x' {
			i = 0
			for i < len(ISBN) {
				summe = summe + (int(ISBN[i]))*faktor
				faktor--
				i++
			}
			for (summe+prüfziffer)%11 != 0 {
				prüfziffer++
			}
			ISBN = append(ISBN, prüfziffer)
		}
	}

	return ISBN

}
