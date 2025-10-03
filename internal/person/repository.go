package person

import (
	"database/sql"
	"fmt"
	"tekoa/internal/shared"
)

type Repository struct {
	db *sql.DB
}

func NewRepository() *Repository {
	return &Repository{db: shared.GetDB()}
}

const (
	TABLE    string = "person"
	NAME     string = "name"
	SURNAME  string = "surname"
	EMAIL    string = "email"
	PASSWORD string = "password"
	BIRTHDAY string = "birthday"
	STATUS   string = "status"
)

func (repo *Repository) Create(p *Person) error {
	sql := fmt.Sprintf(`INSERT INTO %s (%s, %s, %s, %s, %s, %s)`,
		TABLE, NAME, SURNAME, EMAIL, PASSWORD, BIRTHDAY, STATUS)
	sql += ` VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := repo.db.Exec(sql, p.Name, p.Surname, p.Email, p.Password, p.Birthday, p.Status)
	return err
}

func (repo *Repository) GetPersonByEmail(email string) (Person, error) {
	row := repo.db.QueryRow("SELECT id, password FROM person WHERE email = $1", email)
	person := Person{}
	if err := row.Scan(&person.ID, &person.Password); err != nil {
		return Person{}, err
	}

	return person, nil
}
