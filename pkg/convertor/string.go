package convertor

func StringValue(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
func StringPtr(value string) *string {
	return &value
}
