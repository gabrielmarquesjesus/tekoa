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
		connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", Env.Db_user, Env.Db_pass, Env.Db_host, Env.Db_port, Env.Db_name, Env.Db_ssl)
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
