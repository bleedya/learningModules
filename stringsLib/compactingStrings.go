package stringslib

import "unicode"

func IsAlphanumeric(phrase string) bool {
	var containsLetter bool
	var containsNum bool
	for _, v := range phrase {
		if unicode.IsLetter(v) {
			containsLetter = true
		}
		if unicode.IsNumber(v) {
			containsNum = true
		}
		if containsLetter && containsNum {
			return true
		}
	}
	return false
}
