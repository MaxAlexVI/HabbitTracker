package apierr

import "net/http"

type Error struct {
	Status  int
	Message string
}

func (e Error) Error() string {
	return e.Message
}

func BadRequest(message string) error {
	return Error{Status: http.StatusBadRequest, Message: message}
}

func NotFound(message string) error {
	return Error{Status: http.StatusNotFound, Message: message}
}
