package shared

import (
	"database/sql"
	"fmt"
	"sync"

	_ "github.com/lib/pq"
)

var (
	db   *sql.DB
	once sync.Once
)

// ConnectDB initializes the singleton DB instance if not already done.
func ConnectDB() error {
	var err error
	once.Do(func() {
		user := GetEnv("DB_USER", "postgres")
		pass := GetEnv("DB_PASS", "postgres")
		host := GetEnv("DB_HOST", "localhost")
		port := GetEnv("DB_PORT", "5432")
		dbname := GetEnv("DB_NAME", "tekoa")
		sslmode := GetEnv("DB_SSLMODE", "disable")
		connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", user, pass, host, port, dbname, sslmode)
		db, err = sql.Open("postgres", connStr)
		if err != nil {
			return
		}
		if err = db.Ping(); err != nil {
			return
		}
	})

	if err != nil {
		return err
	}
	return nil
}

func GetDB() *sql.DB {
	return db
}
