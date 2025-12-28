package internal

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Runtime int

var ErrInvalidRuntimeFormat = errors.New("invalid runtime format")

func (r Runtime) MarshalJSON() ([]byte, error) {
	return json.Marshal(fmt.Sprintf("%d mins", r))
}

func (r *Runtime) UnmarshalJSON(v []byte) error {
	unquotedString, err := strconv.Unquote(string(v))
	if err != nil {
		return ErrInvalidRuntimeFormat
	}

	strSlice := strings.Split(strings.Trim(unquotedString, " "), " ")

	if len(strSlice) == 1 {
	} else if len(strSlice) != 2 || strSlice[1] != "mins" {
		return ErrInvalidRuntimeFormat
	}

	intVal, err := strconv.Atoi(strSlice[0])
	if err != nil {
		return ErrInvalidRuntimeFormat
	}

	*r = Runtime(intVal)

	return nil
}
