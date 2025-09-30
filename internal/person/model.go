package person

type Person struct {
	ID       int
	Name     string
	Surname  string
	Email    string
	Password string
	Birthday string // Use time.Time for advanced handling
	Status   int16
}

type PersonRegisterRequest struct {
	Name     string `json:"name"`
	Surname  string `json:"surname"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Birthday string `json:"birthday"`
	Status   int16  `json:"status"`
}

type PersonLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
