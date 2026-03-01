package handler

import (
	"encoding/json"
	"main/header_manger"
	"main/property"
	"main/types"
	"net/http"
)

func CreateUser(responseWriter http.ResponseWriter, request *http.Request) {
	if request.Body == nil {
		http.Error(responseWriter, "Empty body", http.StatusBadRequest)
		return
	} else if request.ContentLength == 0 {
		http.Error(responseWriter, "Empty body", http.StatusBadRequest)
		return
	}

	apiKey := request.Header.Get("api-key")

	isApiKeyOk := header_manger.CheckApiKey(apiKey, responseWriter)
	if !isApiKeyOk {
		return
	}

	var newUser types.User

	err := json.NewDecoder(request.Body).Decode(&newUser)

	if err != nil {
		http.Error(responseWriter, "Bad request", http.StatusBadRequest)
		return
	}

	if newUser.Name == "" && newUser.Age == 0 {
		http.Error(responseWriter, "Wrong user data", http.StatusBadRequest)
		return
	}

	property.UserList = append(property.UserList, newUser)

	header_manger.ResponseHeader(responseWriter)

	json.NewEncoder(responseWriter).Encode(property.UserList)

}
