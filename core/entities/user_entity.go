package entities

type User struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	Avatar    string `json:"avatar_url"`
	Gender    string `json:"gender"`
	Bio       string `json:"bio"`
	DOB       string `json:"dob"`
	Status    string `json:"status"`
	LastLogin string `json:"last_login"`
}
