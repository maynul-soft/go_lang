package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// import (
// 	"fmt"
// 	"net/http"
// )

// func helloHandelr(writer http.ResponseWriter, r *http.Request) {
// 	fmt.Fprintln(writer, "This is maynul islamsdfsdf")
// }

// func main() {
// 	mux := http.NewServeMux()

// 	mux.HandleFunc("/hello", helloHandelr)

// 	fmt.Println("server runnint on :3000")

// 	err := http.ListenAndServe(":3000", mux)

// 	if err != nil {

// 		fmt.Println("Error running server", err)

// 	}
// }

type user struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func myFirstHandlerFunc(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(response, "Method not allowed", http.StatusMethodNotAllowed)
		return
	} else {
		// fmt.Fprintln(response, "This is my first path")
		response.Header().Set("Content-type", "application/json")

		user := user{Name: "maynul", Age: 20}

		json.NewEncoder(response).Encode(user)
	}
}

func main() {
	mux := http.NewServeMux()

	myFirstPath := "/first-path"

	mux.HandleFunc(myFirstPath, myFirstHandlerFunc)
	fmt.Println("Server running on :3000")

	err := http.ListenAndServe(":3000", mux)

	if err != nil {
		fmt.Println("Error running server:", err)
	}

}
