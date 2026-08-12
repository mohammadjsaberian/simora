package validator

func IsEmailValid(
	email string,
) bool {

	return EmailRegex.MatchString(email)
}
