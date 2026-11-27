package storage

import "errors"

var (
	KeyNotFoundError  = errors.New("Key Not Found")
	KeyEmptyError     = errors.New("Key is empty")
	StorageFullError  = errors.New("Storage is full")
	InvalidValueError = errors.New("Invalid value")
)
