package main

import (
	"fmt"
	"net/http"

	"greenligh.mohamedattar.top/internal"
	"greenligh.mohamedattar.top/internal/validator"
)

type Movie struct {
	Name    string           `json:"name"`
	Runtime internal.Runtime `json:"runtime"`
}

func (app *application) showMoviesHandler(w http.ResponseWriter, r *http.Request) {
	id, err := getIntegerParam(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	fmt.Fprintf(w, "You are viewing the movide with id %d\n", id)
}

func (app *application) createMovieHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
		Runtime internal.Runtime `json:"runtime"`
	}
	err := internal.ReadRequestJSONBody(w, r, &input)
	if err != nil {
		internal.GlobalErrorHandler(w, internal.BadRequestError(err))
		return
	}

	validator := validator.New()

	movie := Movie {
		Name: input.Name,
		Runtime: input.Runtime,
	}

	validateMovie(&movie, validator)

	if !validator.Valid() {
		internal.GlobalErrorHandler(w, internal.FailedValidationError(validator.Errors))
		return
	}

	internal.CreatedResponse(w, movie)
}

func validateMovie(m *Movie, v *validator.Validator) {
	// Validate name

	v.Check(m.Name != "", "title", "must be provided")
	v.Check(len(m.Name) <= 255, "title", "too long")

	// Validate Runtime
	v.Check(m.Runtime != 0, "runtime", "must be provided")
	v.Check(m.Runtime > 0, "runtime", "must be greater than zero")
}
