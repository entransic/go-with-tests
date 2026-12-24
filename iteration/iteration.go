package iteration

import "strings"

func Repeat(character string) string {

	var chars strings.Builder

	for range 5 {
		chars.WriteString(character)
	}
	return chars.String()
}
