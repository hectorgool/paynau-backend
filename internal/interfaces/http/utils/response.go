package utils

import (
	"fmt"
	"net/http"

	"paynau-backend/internal/domain/errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SuccessResponse representa una respuesta exitosa estándar
type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Message string      `json:"message,omitempty"`
}

// HandleError maneja errores y envía la respuesta HTTP apropiada
func HandleError(c *gin.Context, err error) {
	if appErr, ok := errors.IsAppError(err); ok {
		c.JSON(appErr.StatusCode, errors.ErrorResponse{
			Success: false,
			Error:   appErr,
		})
		return
	}

	// Manejar errores específicos de GORM
	if err == gorm.ErrRecordNotFound {
		appErr := errors.NewNotFoundError("Recurso")
		c.JSON(appErr.StatusCode, errors.ErrorResponse{
			Success: false,
			Error:   appErr,
		})
		return
	}

	// Error interno por defecto
	appErr := errors.NewInternalError("Error interno del servidor", err.Error())
	c.JSON(appErr.StatusCode, errors.ErrorResponse{
		Success: false,
		Error:   appErr,
	})
}

// HandleValidationErrors maneja múltiples errores de validación
func HandleValidationErrors(c *gin.Context, validationErrors []*errors.AppError) {
	if len(validationErrors) == 0 {
		return
	}

	response := errors.ValidationErrorResponse{
		Success: false,
		Error:   validationErrors[0],
	}

	if len(validationErrors) > 1 {
		response.Errors = validationErrors
	}

	c.JSON(http.StatusBadRequest, response)
}

// SendSuccess envía una respuesta exitosa
func SendSuccess(c *gin.Context, statusCode int, data interface{}, message ...string) {
	response := SuccessResponse{
		Success: true,
		Data:    data,
	}

	if len(message) > 0 {
		response.Message = message[0]
	}

	c.JSON(statusCode, response)
}

// SendCreated envía una respuesta de recurso creado
func SendCreated(c *gin.Context, data interface{}) {
	SendSuccess(c, http.StatusCreated, data, "Recurso creado exitosamente")
}

// SendOK envía una respuesta exitosa estándar
func SendOK(c *gin.Context, data interface{}) {
	SendSuccess(c, http.StatusOK, data)
}

// SendDeleted envía una respuesta de eliminación exitosa
func SendDeleted(c *gin.Context, message string) {
	SendSuccess(c, http.StatusOK, nil, message)
}

// ValidateID valida un ID de parámetro de ruta
func ValidateID(idStr string) (uint, *errors.AppError) {
	if idStr == "" {
		return 0, errors.NewValidationError("ID es requerido", "id")
	}

	// Convertir string a uint
	var id uint
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil || id == 0 {
		return 0, errors.NewValidationError("ID inválido", "id")
	}

	return id, nil
}

// ValidateQueryParam valida un parámetro de consulta requerido
func ValidateQueryParam(value, paramName string) *errors.AppError {
	if value == "" {
		message := fmt.Sprintf("Parámetro '%s' es requerido", paramName)
		return errors.NewValidationError(message, paramName)
	}
	return nil
}
