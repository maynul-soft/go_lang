package header_manger

import "net/http"

func ResponseHeader(responseWriter http.ResponseWriter) {
	responseWriter.Header().Set("Content-Type", "application/json")
}
