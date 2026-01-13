package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type user struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

var userList = []user{
	{Name: "Maynul", Email: "email.com", Age: 30},
	{Name: "Afridi", Email: "email.com", Age: 30},
	{Name: "Alamin", Email: "email.com", Age: 30},
}

func main() {

	var mux = http.NewServeMux()

	// fmt.Fprintln("fsdf %d",x)
	fmt.Printf("%T", mux)

	fmt.Println("server running on :8080")

	mux.Handle("GET /home", http.HandlerFunc(handleHome))

	mux.Handle("POST /user", http.HandlerFunc(handleUser))

	listenAndServe(":8080", crosMiddleware(mux))

}

func handleHome(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to Home Page")
}

func handleUser(w http.ResponseWriter, r *http.Request) {

	defer r.Body.Close()

	var newUser user
	err := json.NewDecoder(r.Body).Decode(&newUser)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	userList = append(userList, newUser)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	writerErr := json.NewEncoder(w).Encode(userList)

	if writerErr != nil {
		http.Error(w, "failed to update", http.StatusInternalServerError)
	}

}

func listenAndServe(addr string, handler http.Handler) {
	err := http.ListenAndServe(addr, handler)

	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}

func crosMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Preflight request
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
		}

		next.ServeHTTP(w, r)

	})

}
