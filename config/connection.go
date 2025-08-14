package config

import (
	"database/sql"
)

func InitDBConnection() (*sql.DB, error) {
	dsn := "root:@tcp(127.0.0.1:3306)/article"

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, err
}
