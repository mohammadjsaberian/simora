package param

type GetMeResponse struct {
	ID          uint64 `json:"id"`
	Email       string `json:"email"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	PhoneNumber string `json:"phone_number"`

	Tenant Tenant `json:"tenant"`
	Role   Role   `json:"role"`

	BusinessCurrency string `json:"-"`
	BusinessTimezone string `json:"-"`
}

type Role struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}
