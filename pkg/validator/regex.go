package validator

import "regexp"

var (
	EmailRegex = regexp.MustCompile(
		`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`,
	)

	UpperRegex = regexp.MustCompile(`[A-Z]`)

	LowerRegex = regexp.MustCompile(`[a-z]`)

	NumberRegex = regexp.MustCompile(`[0-9]`)

	SpecialRegex = regexp.MustCompile(
		`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>/?]`,
	)
)
