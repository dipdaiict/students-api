package student

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/dipdaiict/students-api/internal/types"
	"github.com/dipdaiict/students-api/internal/utils/response"
	"github.com/go-playground/validator/v10"
)

func Health() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response.WriteJSON(w, http.StatusOK, response.Success("Student API is healthy", nil))
	}
}

func Create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var student types.Student

		err := json.NewDecoder(r.Body).Decode(&student)

		if errors.Is(err, io.EOF) {
			slog.Error("request body is empty", slog.String("error", err.Error()))
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(errors.New("request body is empty")))
			return
		}

		if err != nil {
			slog.Error("failed to decode student data", slog.String("error", err.Error()))
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(errors.New("invalid student data")))
			return
		}

		// request validation:
		if err := validator.New().Struct(student); err != nil {
			validateErrs := err.(validator.ValidationErrors)
			slog.Error("failed to validate student data", slog.String("error", err.Error()))
			response.WriteJSON(w, http.StatusBadRequest, response.PayloadValidationError(validateErrs))
			return
		}

		slog.Info("Creating a new student")
		response.WriteJSON(w, http.StatusOK, response.Success("Student created successfully", student))
	}
}
