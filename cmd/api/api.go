package api

import (
	"database/sql"
	"go_api_basics/cmd/domains/user"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

type APIServer struct {
	address string
	db      *sql.DB
}

func CreateServer(addr string, db *sql.DB) *APIServer {
	return &APIServer{ //return pointer to APIServer struct
		address: addr,
		db:      db,
	}
}

func (server *APIServer) Run() error {
	router := mux.NewRouter()
	subrouter := router.PathPrefix("/api").Subrouter()

	userHandler := user.NewHandler()
	userHandler.RegisterRoutes(subrouter)

	log.Println("Starting server on", server.address)
	return http.ListenAndServe(server.address, router)

}
