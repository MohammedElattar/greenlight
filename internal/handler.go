package internal

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func GlobalErrorHandler(w http.ResponseWriter, err Error) {
	NormalizeError(&err)

	response := HTTPResponse{
		Data:    nil,
		Code:    err.Code,
		Message: err.Error(),
		Errors:  err.Errors,
	}

	strResponse, e := JSONEncode(response)

	if e.err != nil {
		panic(fmt.Errorf("failed to parse error in handler %v", e))
	}

	if response.Code != 0 {
		w.WriteHeader(int(response.Code))
	} else {
		w.WriteHeader(http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")

	w.Write(strResponse)
}

func NormalizeError(err *Error) {
	handleJSONError(err)
}

func handleJSONError(err *Error) {
	var syntaxError *json.SyntaxError
	var unmarshalTypeError *json.UnmarshalTypeError
	var invalidUnmarshalError *json.InvalidUnmarshalError

	if err.Code == 0 {
		err.Code = http.StatusBadRequest
	}

	switch {
	case errors.As(err.err, &syntaxError):
		err.err = fmt.Errorf("incoming input contains badly formed json (at character %d)", syntaxError.Offset)

	case errors.As(err.err, &unmarshalTypeError):
		if unmarshalTypeError.Field != "" {
			err.err = fmt.Errorf("body contains invalid json type for field %q", unmarshalTypeError.Field)
		} else {
			err.err = fmt.Errorf("body contains invalid json type (at character %d)", unmarshalTypeError.Offset)
		}

	case errors.Is(err.err, io.ErrUnexpectedEOF):
		err.err = errors.New("body contains badly-formed JSON")

	case errors.Is(err.err, io.EOF):
		err.err = errors.New("body contains badly formed json")

	case strings.HasPrefix((*err).Error(), "json: unknown field"):
		fieldName := strings.TrimPrefix(err.err.Error(), "json: unknown field")
		fieldName = strings.TrimSpace(fieldName)
		fieldName = strings.Trim(fieldName, `"`)

		err.err = fmt.Errorf(`json contains unknown key '%s'`, fieldName)

	case errors.As(err.err, &invalidUnmarshalError):
		panic(err.err)
	}
}
