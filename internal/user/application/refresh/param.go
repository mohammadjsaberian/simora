package refresh

type Request struct {
	RefreshToken string
}

type Response struct {
	AccessToken  string
	RefreshToken string
}
