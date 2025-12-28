package internal

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func JSONEncode(v any) ([]byte, Error) {
	val, err := json.Marshal(v)

	return val, BasicError(err)
}

func JSONDecode(dest []byte, v any) error {
	err := json.Unmarshal(dest, v)

	return err
}

func ReadRequestJSONBody(w http.ResponseWriter, r *http.Request, dst any) error {
	maxBytes := 1_048_576
	r.Body = http.MaxBytesReader(w, r.Body, int64(maxBytes))

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	err := decoder.Decode(dst)

	if err != nil && err.Error() == "http: request body too large" {
		err = fmt.Errorf("body must not have more than %d bytes", maxBytes)
	}
	
	e := decoder.Decode(&struct{}{})

	if e != io.EOF {
		return errors.New("body must only contain a single JSON value")
	}

	return err
}
