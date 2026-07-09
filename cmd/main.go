package main

import (
	"go_api_basics/cmd/api"
	"go_api_basics/config"
	"go_api_basics/db"
	"log"

	"github.com/go-sql-driver/mysql"
)

func main() {

	db, dbErr := db.DBStorage(mysql.Config{
		User:                 config.AppEnvs.DBUser,
		Passwd:               config.AppEnvs.DBPassword,
		Addr:                 config.AppEnvs.DBAddress,
		DBName:               config.AppEnvs.DBName,
		Net:                  "tcp",
		AllowNativePasswords: true,
		ParseTime:            true,
	})

	if dbErr != nil {
		log.Fatal("Database connection failure:", dbErr)
	}

	var server = api.CreateServer(":8085", db)
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
