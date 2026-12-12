package api

import (
	"fmt"
	"net/http"
)

type apiError struct {
	Status  int
	Message string
}

func (e *apiError) Error() string {
	return e.Message
}

func badRequest(message string) error {
	return &apiError{Status: http.StatusBadRequest, Message: message}
}

func unauthorized(message string) error {
	return &apiError{Status: http.StatusUnauthorized, Message: message}
}

func forbidden(message string) error {
	return &apiError{Status: http.StatusForbidden, Message: message}
}

func notFound(message string) error {
	return &apiError{Status: http.StatusNotFound, Message: message}
}

func conflict(message string) error {
	return &apiError{Status: http.StatusConflict, Message: message}
}

func required(value, field string) error {
	if value == "" {
		return badRequest(fmt.Sprintf("%s is required.", field))
	}
	return nil
}
