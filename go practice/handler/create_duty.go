package handler

import (
	"encoding/json"
	"fmt"
	"main/header_manger"
	"main/property"
	"main/types"
	"net/http"
)

func CreateDuty(responseWriter http.ResponseWriter, request *http.Request) {
	if request.Body == nil {
		http.Error(responseWriter, "Empty body", http.StatusBadRequest)
		return
	} else if request.ContentLength == 0 {
		http.Error(responseWriter, "Empty body", http.StatusBadRequest)
		return
	}

	var duty types.Duty

	err := json.NewDecoder(request.Body).Decode(&duty)

	if err != nil {
		errMsg := fmt.Sprintf("body not allowed due to: %s", err.Error())

		http.Error(responseWriter, errMsg, http.StatusBadRequest)
		return
	}

	if duty.DutyName == "" {
		http.Error(responseWriter, "Body not allowed due to: %s", http.StatusBadRequest)
		return
	}

	property.DutyList = append(property.DutyList, duty)

	header_manger.ResponseHeader(responseWriter)
	json.NewEncoder(responseWriter).Encode(property.DutyList)
}
