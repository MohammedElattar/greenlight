package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
	"greenligh.mohamedattar.top/internal"
)

func (app *application) routes() *httprouter.Router {
	router := httprouter.New()

	router.HandlerFunc(http.MethodGet, "/v1/healthcheck", app.createHealthCheckHandler)

	// Movies
	router.HandlerFunc(http.MethodGet, "/v1/movies/:id", app.showMoviesHandler)
	router.HandlerFunc(http.MethodPost, "/v1/movies", app.createMovieHandler)

	router.NotFound = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "Application/json")

		json, _ := internal.JSONEncode(
			internal.HTTPResponse{
				Message: "The requested route could not be found",
				Code:    404,
				Data:    nil,
			},
		)

		w.Write(json)
	})

	return router
}
