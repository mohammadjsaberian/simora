package validator

import "strings"

func ValidatePassword(password string) bool {

	if len(password) < 8 || len(password) > 72 {
		return false
	}

	if strings.Contains(password, " ") {
		return false
	}

	return UpperRegex.MatchString(password) &&
		LowerRegex.MatchString(password) &&
		NumberRegex.MatchString(password) &&
		SpecialRegex.MatchString(password)
}
