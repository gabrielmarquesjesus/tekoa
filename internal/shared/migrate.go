package shared

import (
	"database/sql"
)

func RunMigrations(db *sql.DB) error {
	queries := []string{

		`CREATE TABLE IF NOT EXISTS person (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			surname VARCHAR NOT NULL,
			email VARCHAR NOT NULL UNIQUE,
			password VARCHAR NOT NULL,
			birthday DATE NOT NULL,
			status SMALLINT NOT NULL
		)`,
	}
	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			return err
		}
	}
	return nil
}
