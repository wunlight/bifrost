package response

import (
	"encoding/json"
	"net/http"
)

func DecodeJSON(r *http.Request, destination any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(destination)
}

func JSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, ErrorResponse{
		Success: false,
		Error:   message,
	})
}

func Success(w http.ResponseWriter, status int, data any) {
	JSON(w, status, SuccessResponse{
		Success: true,
		Data:    data,
	})
}
