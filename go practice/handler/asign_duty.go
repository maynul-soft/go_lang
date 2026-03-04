package handler

import (
	"encoding/json"
	"fmt"
	"main/header_manger"
	"main/property"
	"main/types"
	"net/http"
	"time"
)

func AssignDuty(responseWriter http.ResponseWriter, request *http.Request) {
	if request.Body == nil {
		http.Error(responseWriter, "please provide duty id", http.StatusBadRequest)
	}

	var assignDuty types.AssignDuty

	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()

	err := decoder.Decode(&assignDuty)

	fmt.Println(assignDuty)

	if err != nil {
		errMsg := fmt.Sprintf("failed to load the body due to: %s", err.Error())
		http.Error(responseWriter, errMsg, http.StatusBadRequest)
		return
	}

	property.Sainik[assignDuty.SainikId].Duty = &property.DutyList[assignDuty.DutyId]

	header_manger.ResponseHeader(responseWriter)
	json.NewEncoder(responseWriter).Encode(property.Sainik[assignDuty.SainikId])

	go printAndRemoveDuty(property.Sainik[assignDuty.SainikId])

}

func printAndRemoveDuty(soldier types.Sainik) {
	fmt.Println(soldier)

	duty := soldier.Duty

	if duty != nil {
		startTime := duty.StartTime
		endTime := duty.EndTime

		dif := endTime.Sub(startTime)

		time.Sleep(dif)

		soldier.Duty = nil

		fmt.Println(soldier)
	}
}
