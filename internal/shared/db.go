package shared

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

func ConnectDB() (*sql.DB, error) {
	user := GetEnv("DB_USER", "postgres")
	pass := GetEnv("DB_PASS", "123456")
	host := GetEnv("DB_HOST", "localhost")
	port := GetEnv("DB_PORT", "5433")
	dbname := GetEnv("DB_NAME", "tekoa")
	sslmode := GetEnv("DB_SSLMODE", "disable")
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", user, pass, host, port, dbname, sslmode)
	return sql.Open("postgres", connStr)
}
