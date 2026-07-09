package student

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/dipdaiict/students-api/internal/storage"
	"github.com/dipdaiict/students-api/internal/types"
	"github.com/dipdaiict/students-api/internal/utils/response"
	"github.com/go-playground/validator/v10"
)

func Health() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response.WriteJSON(w, http.StatusOK, response.Success("Student API is healthy", nil))
	}
}

// parseStudentID extracts and parses the "id" path value, writing a 400 response on failure.
func parseStudentID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(errors.New("invalid student id")))
		return 0, false
	}
	return id, true
}

// decodeAndValidateStudent decodes the request body into a Student and validates it,
// writing the appropriate error response on failure.
func decodeAndValidateStudent(w http.ResponseWriter, r *http.Request) (types.Student, bool) {
	var student types.Student

	err := json.NewDecoder(r.Body).Decode(&student)

	if errors.Is(err, io.EOF) {
		slog.Error("request body is empty", slog.String("error", err.Error()))
		response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(errors.New("request body is empty")))
		return types.Student{}, false
	}

	if err != nil {
		slog.Error("failed to decode student data", slog.String("error", err.Error()))
		response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(errors.New("invalid student data")))
		return types.Student{}, false
	}

	if err := validator.New().Struct(student); err != nil {
		validateErrs := err.(validator.ValidationErrors)
		slog.Error("failed to validate student data", slog.String("error", err.Error()))
		response.WriteJSON(w, http.StatusBadRequest, response.PayloadValidationError(validateErrs))
		return types.Student{}, false
	}

	return student, true
}

// handleStudentNotFound writes a 404 response if err is sql.ErrNoRows and reports whether it did.
func handleStudentNotFound(w http.ResponseWriter, err error) bool {
	if errors.Is(err, sql.ErrNoRows) {
		response.WriteJSON(w, http.StatusNotFound, response.GeneralError(errors.New("student not found")))
		return true
	}
	return false
}

func Create(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		student, ok := decodeAndValidateStudent(w, r)
		if !ok {
			return
		}

		slog.Info("Creating a new student")

		id, err := storage.CreateStudent(student.Name, student.Email, student.Age)
		if err != nil {
			slog.Error("failed to create student", slog.String("error", err.Error()))
			response.WriteJSON(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}
		student.ID = id

		response.WriteJSON(w, http.StatusCreated, response.Success("Student created successfully", student))
	}
}

func GetStudents(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("Fetching all students")

		students, err := storage.GetStudents()
		if err != nil {
			slog.Error("failed to fetch students", slog.String("error", err.Error()))
			response.WriteJSON(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJSON(w, http.StatusOK, response.Success("Students fetched successfully", students))
	}
}

func GetStudentById(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseStudentID(w, r)
		if !ok {
			return
		}

		slog.Info("Fetching student", slog.Int64("id", id))

		student, err := storage.GetStudentById(id)
		if handleStudentNotFound(w, err) {
			return
		}
		if err != nil {
			slog.Error("failed to fetch student", slog.String("error", err.Error()))
			response.WriteJSON(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJSON(w, http.StatusOK, response.Success("Student fetched successfully", student))
	}
}

func UpdateStudentById(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseStudentID(w, r)
		if !ok {
			return
		}

		student, ok := decodeAndValidateStudent(w, r)
		if !ok {
			return
		}

		slog.Info("Updating student", slog.Int64("id", id))

		updated, err := storage.UpdateStudentById(id, student.Name, student.Email, student.Age)
		if handleStudentNotFound(w, err) {
			return
		}
		if err != nil {
			slog.Error("failed to update student", slog.String("error", err.Error()))
			response.WriteJSON(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJSON(w, http.StatusOK, response.Success("Student updated successfully", updated))
	}
}

func DeleteStudentById(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseStudentID(w, r)
		if !ok {
			return
		}

		slog.Info("Deleting student", slog.Int64("id", id))

		err := storage.DeleteStudentById(id)
		if handleStudentNotFound(w, err) {
			return
		}
		if err != nil {
			slog.Error("failed to delete student", slog.String("error", err.Error()))
			response.WriteJSON(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJSON(w, http.StatusOK, response.Success("Student deleted successfully", nil))
	}
}
