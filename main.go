package errors

import (
	stderrors "errors"
	"net/http"

	"go.uber.org/zap"
)

func newExampleApplication() *application {
	return &application{
		logger: zap.NewNop().Sugar(),
	}
}

func NewExampleMux() http.Handler {
	app := newExampleApplication()
	mux := http.NewServeMux()

	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"message": "request completed",
		})
	})

	mux.HandleFunc("/bad-request", func(w http.ResponseWriter, r *http.Request) {
		app.badRequestResponse(w, r, stderrors.New("name is required"))
	})

	mux.HandleFunc("/not-found", func(w http.ResponseWriter, r *http.Request) {
		app.notFoundRequest(w, r, stderrors.New("user not found"))
	})

	mux.HandleFunc("/internal-error", func(w http.ResponseWriter, r *http.Request) {
		app.internalServerError(w, r, stderrors.New("database unavailable"))
	})

	return mux
}

