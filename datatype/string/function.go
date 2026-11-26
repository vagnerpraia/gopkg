package gpstring

import (
	"unicode"
)

func Capitalize(str string) string {

	if str == "" {
		return str
	}

	runes := []rune(str)
	runes[0] = unicode.ToUpper(runes[0])

	return string(runes)
}
