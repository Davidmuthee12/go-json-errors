package errors

import (
	"net/http"

	"go.uber.org/zap"
)

type application struct {
	logger *zap.SugaredLogger
}

func (app *application) internalServerError(w http.ResponseWriter, r *http.Request, err error) {
	var errorMessage any
	if err != nil {
		errorMessage = err.Error()
	}

	app.logger.Errorw("internal server error", "method", r.Method, "path", r.URL.Path, "error", errorMessage)

	writeJSONError(w, http.StatusInternalServerError, "the server encountered an error")
}

func (app *application) badRequestResponse(w http.ResponseWriter, r *http.Request, err error) {
	app.logger.Warnf("Bad Request", "method", r.Method, "path", r.URL.Path, "error", err.Error())

	writeJSONError(w, http.StatusBadRequest, err.Error())
}

func (app *application) notFoundRequest(w http.ResponseWriter, r *http.Request, err error) {
	app.logger.Warnf("not found error", "method", r.Method, "path", r.URL.Path, "error", err.Error())

	writeJSONError(w, http.StatusNotFound, "resource not found")
}

