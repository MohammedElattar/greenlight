package main

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

func getParamByName(r *http.Request, name string) string {
	params := httprouter.ParamsFromContext(r.Context())

	return params.ByName(name)
}

func getIntegerParam(r *http.Request, name string) (int64, error) {
	param, err := strconv.ParseInt(getParamByName(r, name), 10, 64)

	if err != nil || param < 1 {
		return 0, fmt.Errorf("record not found, it must be integer and greater than 1")
	}

	return param, nil
}
