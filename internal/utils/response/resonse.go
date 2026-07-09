package response

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

type Response struct {
	Status  string      `json:"status"`
	Message string      `json:"message,omitempty"`
	Error   string      `json:"error,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

const (
	StatusOK    = "OK"
	StatusError = "Error"
)

func WriteJSON(w http.ResponseWriter, statusCode int, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	return json.NewEncoder(w).Encode(data)
}

func Success(message string, data interface{}) Response {
	return Response{
		Status:  StatusOK,
		Message: message,
		Data:    data,
	}
}

func GeneralError(err error) Response {
	return Response{
		Status: StatusError,
		Error:  err.Error(),
	}
}

func PayloadValidationError(err validator.ValidationErrors) Response {
	var errMsgs []string
	for _, e := range err {
		switch e.ActualTag() {
		case "required":
			errMsgs = append(errMsgs, e.Field()+" is required")
		default:
			errMsgs = append(errMsgs, e.Field()+" is invalid")
		}
	}
	return Response{
		Status: StatusError,
		Error:  strings.Join(errMsgs, ", "),
	}
}
