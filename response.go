// Package response provides helpers for writing consistent JSON HTTP responses.
// It wraps responses in a standard envelope with message, data, and http_status fields.
package response

import (
	"encoding/json"
	"net/http"
)

type defaultMeta struct {
	Data       interface{} `json:"data,omitempty"`
	Message    string      `json:"message,omitempty"`
	HttpStatus int         `json:"http_status"`
}

// Respond writes data as JSON to w with the given HTTP status code.
// It sets the Content-Type header to application/json.
func Respond(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// WriteSuccess writes a successful JSON response with the given data and message.
// The HTTP status defaults to 200 OK if not provided.
//
// Example:
//
//	response.WriteSuccess(w, user, "user retrieved")
//	response.WriteSuccess(w, user, "user created", http.StatusCreated)
func WriteSuccess(w http.ResponseWriter, data interface{}, message string, status ...int) {
	httpStatus := http.StatusOK
	if len(status) > 0 {
		httpStatus = status[0]
	}

	meta := defaultMeta{
		Message:    message,
		Data:       data,
		HttpStatus: httpStatus,
	}

	Respond(w, meta, httpStatus)
}

// WriteError writes an error JSON response using the error's message.
// The HTTP status defaults to 500 Internal Server Error if not provided.
//
// Example:
//
//	response.WriteError(w, err)
//	response.WriteError(w, err, http.StatusBadRequest)
func WriteError(w http.ResponseWriter, err error, status ...int) {
	httpStatusError := http.StatusInternalServerError
	if len(status) > 0 {
		httpStatusError = status[0]
	}

	meta := defaultMeta{
		Message:    err.Error(),
		HttpStatus: httpStatusError,
	}

	Respond(w, meta, httpStatusError)
}
