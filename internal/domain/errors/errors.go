package errors

import (
	"fmt"
	"net/http"
)

// ErrorType representa el tipo de error
type ErrorType string

const (
	ErrorTypeValidation   ErrorType = "VALIDATION_ERROR"
	ErrorTypeNotFound     ErrorType = "NOT_FOUND"
	ErrorTypeConflict     ErrorType = "CONFLICT"
	ErrorTypeInternal     ErrorType = "INTERNAL_ERROR"
	ErrorTypeUnauthorized ErrorType = "UNAUTHORIZED"
	ErrorTypeForbidden    ErrorType = "FORBIDDEN"
	ErrorTypeBadRequest   ErrorType = "BAD_REQUEST"
)

// AppError representa un error de aplicación con contexto
type AppError struct {
	Type       ErrorType `json:"type"`
	Message    string    `json:"message"`
	Details    string    `json:"details,omitempty"`
	Field      string    `json:"field,omitempty"`
	StatusCode int       `json:"-"`
}

// Error implementa la interfaz error
func (e *AppError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s (%s)", e.Type, e.Message, e.Details)
	}
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

// ErrorResponse representa la estructura de respuesta de error estándar
type ErrorResponse struct {
	Success bool      `json:"success"`
	Error   *AppError `json:"error"`
}

// ValidationErrorResponse representa errores de validación múltiples
type ValidationErrorResponse struct {
	Success bool        `json:"success"`
	Error   *AppError   `json:"error"`
	Errors  []*AppError `json:"errors,omitempty"`
}

// NewValidationError crea un nuevo error de validación
func NewValidationError(message string, field ...string) *AppError {
	fieldName := ""
	if len(field) > 0 {
		fieldName = field[0]
	}
	return &AppError{
		Type:       ErrorTypeValidation,
		Message:    message,
		Field:      fieldName,
		StatusCode: http.StatusBadRequest,
	}
}

// NewNotFoundError crea un nuevo error de recurso no encontrado
func NewNotFoundError(resource string) *AppError {
	return &AppError{
		Type:       ErrorTypeNotFound,
		Message:    fmt.Sprintf("%s no encontrado", resource),
		StatusCode: http.StatusNotFound,
	}
}

// NewConflictError crea un nuevo error de conflicto
func NewConflictError(message string) *AppError {
	return &AppError{
		Type:       ErrorTypeConflict,
		Message:    message,
		StatusCode: http.StatusConflict,
	}
}

// NewInternalError crea un nuevo error interno
func NewInternalError(message string, details ...string) *AppError {
	detail := ""
	if len(details) > 0 {
		detail = details[0]
	}
	return &AppError{
		Type:       ErrorTypeInternal,
		Message:    message,
		Details:    detail,
		StatusCode: http.StatusInternalServerError,
	}
}

// NewBadRequestError crea un nuevo error de solicitud incorrecta
func NewBadRequestError(message string) *AppError {
	return &AppError{
		Type:       ErrorTypeBadRequest,
		Message:    message,
		StatusCode: http.StatusBadRequest,
	}
}

// NewUnauthorizedError crea un nuevo error de no autorizado
func NewUnauthorizedError(message string) *AppError {
	return &AppError{
		Type:       ErrorTypeUnauthorized,
		Message:    message,
		StatusCode: http.StatusUnauthorized,
	}
}

// NewForbiddenError crea un nuevo error de prohibido
func NewForbiddenError(message string) *AppError {
	return &AppError{
		Type:       ErrorTypeForbidden,
		Message:    message,
		StatusCode: http.StatusForbidden,
	}
}

// IsAppError verifica si un error es de tipo AppError
func IsAppError(err error) (*AppError, bool) {
	if appErr, ok := err.(*AppError); ok {
		return appErr, true
	}
	return nil, false
}

// GetStatusCode obtiene el código de estado HTTP apropiado para un error
func GetStatusCode(err error) int {
	if appErr, ok := IsAppError(err); ok {
		return appErr.StatusCode
	}
	return http.StatusInternalServerError
}
