package main

import (
	"fmt"
	"net/http"
)

func (app *application) createHealthCheckHandler(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintln(w, "status: available")
}
