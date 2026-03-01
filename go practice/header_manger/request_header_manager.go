package header_manger

import "net/http"

func CheckApiKey(apiKey string, responseWriter http.ResponseWriter) bool {
	if apiKey == "" {
		http.Error(responseWriter, "api-key missing", http.StatusUnauthorized)
		return false
	}

	if apiKey != "1234" {
		http.Error(responseWriter, "wrong api key", http.StatusUnauthorized)
		return false
	}
	return true
}
