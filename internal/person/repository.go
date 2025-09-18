package person

import (
	"database/sql"
)

func InsertPerson(db *sql.DB, p *Person) error {
	_, err := db.Exec(`INSERT INTO person (name, surname, email, password, birthday, status) VALUES ($1, $2, $3, $4, $5, $6)`,
		p.Name, p.Surname, p.Email, p.Password, p.Birthday, p.Status)
	return err
}

func GetPersonPasswordByEmail(db *sql.DB, email string) (string, error) {
	var storedHash string
	row := db.QueryRow("SELECT password FROM person WHERE email = $1", email)
	if err := row.Scan(&storedHash); err != nil {
		return "", err
	}
	return storedHash, nil
}
