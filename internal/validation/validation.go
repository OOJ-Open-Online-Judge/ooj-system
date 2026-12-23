package validation

import (
	"unicode"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

var (
	ValidPassword,
	ValidName validation.StringRule
)

func init() {
	ValidPassword = validation.NewStringRule(validPassword, "The password should have at least 1 lowercase latin letter, 1 uppercase latin letter and 1 digit")
	ValidName = validation.NewStringRule(validName, "A name should only consist of letters, spaces and the characters ., - and '")
}

func validPassword(s string) bool {
	hasDigit, hasUppercaseLetter, hasLowercaseLetter := false, false, false
	for _, c := range s {
		hasDigit = hasDigit || digit(c)
		hasUppercaseLetter = hasUppercaseLetter || uppercase(c)
		hasLowercaseLetter = hasLowercaseLetter || lowercase(c)
	}
	return hasDigit && hasUppercaseLetter && hasLowercaseLetter
}

func validName(s string) bool {
	for _, c := range s {
		if !unicode.IsLetter(c) && c != ' ' && c != '.' && c != '-' && c != '\'' {
			return false
		}
	}
	return true
}

func lowercase(c rune) bool {
	return 'a' <= c && c <= 'z'
}
func uppercase(c rune) bool {
	return 'A' <= c && c <= 'Z'
}
func digit(c rune) bool {
	return '0' <= c && c <= '9'
}
