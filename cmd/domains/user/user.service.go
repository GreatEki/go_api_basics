package user

import (
	"net/http"

	"github.com/gorilla/mux"
)

type Handler struct {
}

func NewHandler() *Handler {
	return &Handler{}
}

func (handler *Handler) RegisterRoutes(subRouter *mux.Router) {
	subRouter.HandleFunc("/users", handler.handleLogin).Methods(http.MethodPost)
	subRouter.HandleFunc("/register", handler.handleRegisterUser).Methods(http.MethodPost)

}

func (handler *Handler) handleLogin(writer http.ResponseWriter, req *http.Request) {

}

func (handler *Handler) handleRegisterUser(writer http.ResponseWriter, req *http.Request) {

}
