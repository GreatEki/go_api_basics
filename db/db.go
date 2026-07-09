package db

import (
	"database/sql"
	"log"

	"github.com/go-sql-driver/mysql"
)

func DBStorage(config mysql.Config) (*sql.DB, error) {
	db, err := sql.Open("mysql", config.FormatDSN())

	if err != nil {
		log.Fatal("Error connecting to database: ", err)
	}

	log.Println("Database connection established successfully")
	return db, nil
}
