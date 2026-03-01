package handler

import (
	"encoding/json"
	"fmt"
	"main/header_manger"
	"main/property"
	"main/types"
	"net/http"
)

func CreateSainik(responseWriter http.ResponseWriter, request *http.Request) {
	if request.Body == nil {
		http.Error(responseWriter, "Empty body", http.StatusBadRequest)
		return
	} else if request.ContentLength == 0 {
		http.Error(responseWriter, "Empty body", http.StatusBadRequest)
		return
	}

	var newSainik types.Sainik

	err := json.NewDecoder(request.Body).Decode(&newSainik)

	if err != nil {
		errMsg := fmt.Sprintf("body not allowed due to: %s", err.Error())

		http.Error(responseWriter, errMsg, http.StatusBadRequest)
		return
	}

	if newSainik.Name == "" {
		http.Error(responseWriter, "Body not allowed due to:", http.StatusBadRequest)
		return
	}

	property.Sainik = append(property.Sainik, newSainik)

	header_manger.ResponseHeader(responseWriter)
	json.NewEncoder(responseWriter).Encode(property.Sainik)

}
