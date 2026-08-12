package param

type LoginRequest struct {
	Email string `json:"email"`

	Password string `json:"password"`
}

type LoginResponse struct {
	Auth Auth `json:"auth"`

	User User `json:"user"`
}
