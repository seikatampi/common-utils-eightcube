package errs

import (
	"encoding/json"
	"errors"
	"net/http"

	"gitlab.nzminds.in/avrox-ai/backend/common-utils/logger"
	"go.uber.org/zap"
)

type AppError struct {
	Code    int    `json:",omitempty"`
	Message string `json:"message"`
}

func (e AppError) AsMessage() *AppError {
	return &AppError{
		Message: e.Message,
	}
}

func NewNotFoundError(message string) *AppError {
	return &AppError{
		Message: message,
		Code:    http.StatusNotFound,
	}
}

func NewUnexpectedError(message string) *AppError {
	return &AppError{
		Message: message,
		Code:    http.StatusInternalServerError,
	}
}

func NewValidationError(message string) *AppError {
	return &AppError{
		Message: message,
		Code:    http.StatusUnprocessableEntity,
	}
}

func NewAuthenticationError(message string) *AppError {
	return &AppError{
		Message: message,
		Code:    http.StatusUnauthorized,
	}
}

func NewAuthorizationError(message string) *AppError {
	return &AppError{
		Message: message,
		Code:    http.StatusForbidden,
	}
}

func NewBadRequestError(message string) *AppError {
	return &AppError{
		Message: message,
		Code:    http.StatusBadRequest,
	}
}

func (a *AppError) AsError() error {
	return errors.New(a.Message)
}

// NewConflictError creates a new AppError for conflict errors (HTTP 409).
// Use this when a request conflicts with the current state of the resource, such as duplicate data.
func NewConflictError(message string) *AppError {
	logger.Warn("Conflict error", zap.String("error", message))
	return &AppError{
		Message: message,
		Code:    http.StatusConflict,
	}
}

// NewTooManyRequestsError creates a new AppError for rate-limiting errors (HTTP 429).
// Use this when a user exceeds the allowed number of requests.
func NewTooManyRequestsError(message string) *AppError {
	logger.Warn("Too many requests error", zap.String("error", message))
	return &AppError{
		Message: message,
		Code:    http.StatusTooManyRequests,
	}
}

// HandleError logs the error and returns an appropriate HTTP response.
// This function can be used to standardize error handling in your HTTP handlers.
func HandleError(w http.ResponseWriter, err *AppError) {
	// Log the error based on its status code
	switch err.Code {
	case http.StatusInternalServerError:
		logger.Error("Internal Server Error", zap.String("error", err.Message))
	case http.StatusNotFound:
		logger.Warn("Resource Not Found", zap.String("error", err.Message))
	case http.StatusUnprocessableEntity:
		logger.Warn("Validation Error", zap.String("error", err.Message))
	case http.StatusUnauthorized:
		logger.Warn("Authentication Error", zap.String("error", err.Message))
	case http.StatusForbidden:
		logger.Warn("Authorization Error", zap.String("error", err.Message))
	case http.StatusConflict:
		logger.Warn("Conflict Error", zap.String("error", err.Message))
	case http.StatusBadRequest:
		logger.Warn("Bad Request Error", zap.String("error", err.Message))
	case http.StatusTooManyRequests:
		logger.Warn("Too Many Requests Error", zap.String("error", err.Message))
	default:
		logger.Warn("Unknown Error", zap.String("error", err.Message))
	}

	// Write the error response
	w.WriteHeader(err.Code)
	jsonErr := json.NewEncoder(w).Encode(err.AsMessage())
	if jsonErr != nil {
		logger.Error("Failed to write JSON response", zap.Error(jsonErr))
	}
}
