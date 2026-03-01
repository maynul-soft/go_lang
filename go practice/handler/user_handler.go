package handler

import (
	"encoding/json"
	"fmt"
	"main/property"
	"main/types"
	"net/http"
)

func UserHandler(responseWriter http.ResponseWriter, request *http.Request) {
	fmt.Printf("route hit")

	newUser := types.User{
		Name: "Maynul",
		Age:  28,
	}

	property.UserList = append(property.UserList, newUser)

	json.NewEncoder(responseWriter).Encode(property.UserList)

}
