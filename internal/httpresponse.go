// Package internal
package internal

import (
	"encoding/json"
	"net/http"
)

type HTTPData = any

var (
	EmptyObject = struct{}{}
	EmptySlice  = []struct{}{}
)

type (
	HTTPStatusCode int32
	HTTPResponse   struct {
		Data    HTTPData          `json:"data"`
		Message string            `json:"message"`
		Code    HTTPStatusCode    `json:"code"`
		Errors  map[string]string `json:"errors"`
	}
)

func ErrorResponse(w http.ResponseWriter, message string, data any) {
	baseResponse(w, data, message, 500, nil)
}

func CreatedResponse(w http.ResponseWriter, data any) {
	baseResponse(w, data, "Resource has been created", 201, nil)
}

func baseResponse(
	w http.ResponseWriter,
	data any,
	message string,
	code HTTPStatusCode,
	errors map[string]string,
) {
	response := HTTPResponse{
		Data:    data,
		Message: message,
		Code:    code,
		Errors: errors, 
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(int(code))
	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		panic(err)
	}
}
