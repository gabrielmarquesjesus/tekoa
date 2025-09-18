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
