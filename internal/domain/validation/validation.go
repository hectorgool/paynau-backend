package validation

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"paynau-backend/internal/domain/entities"
	"paynau-backend/internal/domain/errors"
)

// ValidateProduct valida un producto y retorna errores de validación
func ValidateProduct(product *entities.Product) []*errors.AppError {
	var validationErrors []*errors.AppError

	// Validar nombre
	if strings.TrimSpace(product.Nombre) == "" {
		validationErrors = append(validationErrors, errors.NewValidationError("El nombre del producto es requerido", "nombre"))
	} else if utf8.RuneCountInString(product.Nombre) > 255 {
		validationErrors = append(validationErrors, errors.NewValidationError("El nombre del producto no puede exceder 255 caracteres", "nombre"))
	} else if utf8.RuneCountInString(product.Nombre) < 2 {
		validationErrors = append(validationErrors, errors.NewValidationError("El nombre del producto debe tener al menos 2 caracteres", "nombre"))
	}

	// Validar descripción
	if product.Descripcion != "" && utf8.RuneCountInString(product.Descripcion) > 1000 {
		validationErrors = append(validationErrors, errors.NewValidationError("La descripción no puede exceder 1000 caracteres", "descripcion"))
	}

	// Validar precio
	if product.Precio <= 0 {
		validationErrors = append(validationErrors, errors.NewValidationError("El precio debe ser mayor a 0", "precio"))
	} else if product.Precio > 999999.99 {
		validationErrors = append(validationErrors, errors.NewValidationError("El precio no puede exceder 999,999.99", "precio"))
	}

	// Validar stock
	if product.Stock < 0 {
		validationErrors = append(validationErrors, errors.NewValidationError("El stock no puede ser negativo", "stock"))
	} else if product.Stock > 999999 {
		validationErrors = append(validationErrors, errors.NewValidationError("El stock no puede exceder 999,999 unidades", "stock"))
	}

	return validationErrors
}

// ValidateOrder valida una orden y retorna errores de validación
func ValidateOrder(order *entities.Order) []*errors.AppError {
	var validationErrors []*errors.AppError

	// Validar ID de producto
	if order.IDProducto == 0 {
		validationErrors = append(validationErrors, errors.NewValidationError("El ID del producto es requerido", "id_producto"))
	}

	// Validar cantidad
	if order.Cantidad <= 0 {
		validationErrors = append(validationErrors, errors.NewValidationError("La cantidad debe ser mayor a 0", "cantidad"))
	} else if order.Cantidad > 10000 {
		validationErrors = append(validationErrors, errors.NewValidationError("La cantidad no puede exceder 10,000 unidades por orden", "cantidad"))
	}

	// Validar total (si se proporciona)
	if order.Total < 0 {
		validationErrors = append(validationErrors, errors.NewValidationError("El total no puede ser negativo", "total"))
	}

	return validationErrors
}

// ValidateProductUpdate valida una actualización de producto
func ValidateProductUpdate(product *entities.Product) []*errors.AppError {
	var validationErrors []*errors.AppError

	// Validar ID
	if product.ID == 0 {
		validationErrors = append(validationErrors, errors.NewValidationError("El ID del producto es requerido para actualización", "id"))
	}

	// Aplicar las mismas validaciones que para creación
	validationErrors = append(validationErrors, ValidateProduct(product)...)

	return validationErrors
}

// ValidateOrderUpdate valida una actualización de orden
func ValidateOrderUpdate(order *entities.Order) []*errors.AppError {
	var validationErrors []*errors.AppError

	// Validar ID
	if order.ID == 0 {
		validationErrors = append(validationErrors, errors.NewValidationError("El ID de la orden es requerido para actualización", "id"))
	}

	// Aplicar las mismas validaciones que para creación
	validationErrors = append(validationErrors, ValidateOrder(order)...)

	return validationErrors
}

// ValidateID valida que un ID sea válido
func ValidateID(id uint, resourceName string) *errors.AppError {
	if id == 0 {
		return errors.NewValidationError("ID inválido", "id")
	}
	return nil
}

// ValidateSearchQuery valida una consulta de búsqueda
func ValidateSearchQuery(query string) *errors.AppError {
	if strings.TrimSpace(query) == "" {
		return errors.NewValidationError("El término de búsqueda es requerido", "query")
	}

	if utf8.RuneCountInString(query) < 2 {
		return errors.NewValidationError("El término de búsqueda debe tener al menos 2 caracteres", "query")
	}

	if utf8.RuneCountInString(query) > 100 {
		return errors.NewValidationError("El término de búsqueda no puede exceder 100 caracteres", "query")
	}

	// Validar que no contenga solo caracteres especiales
	alphanumericRegex := regexp.MustCompile(`[a-zA-Z0-9]`)
	if !alphanumericRegex.MatchString(query) {
		return errors.NewValidationError("El término de búsqueda debe contener al menos un carácter alfanumérico", "query")
	}

	return nil
}

// ValidateDateRange valida un rango de fechas
func ValidateDateRange(startDate, endDate string) []*errors.AppError {
	var validationErrors []*errors.AppError

	if startDate == "" {
		validationErrors = append(validationErrors, errors.NewValidationError("La fecha de inicio es requerida", "start_date"))
	}

	if endDate == "" {
		validationErrors = append(validationErrors, errors.NewValidationError("La fecha de fin es requerida", "end_date"))
	}

	// Validar formato de fecha (YYYY-MM-DD)
	dateRegex := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

	if startDate != "" && !dateRegex.MatchString(startDate) {
		validationErrors = append(validationErrors, errors.NewValidationError("Formato de fecha inválido para start_date. Use YYYY-MM-DD", "start_date"))
	}

	if endDate != "" && !dateRegex.MatchString(endDate) {
		validationErrors = append(validationErrors, errors.NewValidationError("Formato de fecha inválido para end_date. Use YYYY-MM-DD", "end_date"))
	}

	return validationErrors
}

// HasValidationErrors verifica si hay errores de validación
func HasValidationErrors(errors []*errors.AppError) bool {
	return len(errors) > 0
}

// CreateValidationErrorResponse crea una respuesta de error de validación
func CreateValidationErrorResponse(validationErrors []*errors.AppError) *errors.ValidationErrorResponse {
	if len(validationErrors) == 0 {
		return nil
	}

	// Usar el primer error como error principal
	mainError := validationErrors[0]

	// Si hay múltiples errores, incluirlos todos
	var allErrors []*errors.AppError
	if len(validationErrors) > 1 {
		allErrors = validationErrors
	}

	return &errors.ValidationErrorResponse{
		Success: false,
		Error:   mainError,
		Errors:  allErrors,
	}
}
