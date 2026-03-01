package routes

import (
	"main/handler"
	"net/http"
)

func Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /users", handler.UserHandler)
	mux.HandleFunc("POST /create_user", handler.CreateUser)
	mux.HandleFunc("POST /create_duty", handler.CreateDuty)
	mux.HandleFunc("POST /create_sainik", handler.CreateSainik)
	mux.HandleFunc("POST /assign_duty", handler.AssignDuty)
}
