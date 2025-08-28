package handler

import "errors"

var (
	errEmptyBody   = errors.New("body of the request is empty")
	errInvalidType = errors.New("Content-Type of the request is invalid. Possible values: application/json, application/xml")
)
