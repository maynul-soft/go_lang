package main

import (
	"fmt"
	"main/routes"
	"net/http"
	"time"
)

func main() {
	mux := http.NewServeMux()

	routes.Routes(mux)
	// go autoCallApi()

	fmt.Println("Server running on port :8080")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		fmt.Printf("Server failed to run for following reason: %s{}", err)
	}

}

func autoCallApi() {
	time.Sleep(time.Minute * 1)
	print("called")
}
