package services

// LoggerService define la interfaz para el sistema de logging
// Esta interfaz está en el dominio para mantener la inversión de dependencias
// Principio de Inversión de Dependencias: las capas superiores dependen de esta abstracción
type LoggerService interface {
	// Métodos básicos de logging
	Info(message string, fields ...LogField)
	Error(message string, err error, fields ...LogField)
	Debug(message string, fields ...LogField)
	Warn(message string, fields ...LogField)

	// Métodos específicos para el contexto de la aplicación
	LogRequest(method, path, userID, requestID string, statusCode int, duration int64)
	LogError(operation string, err error, fields ...LogField)
	LogBusinessEvent(event string, fields ...LogField)

	// Métodos para crear loggers con contexto
	WithFields(fields ...LogField) LoggerService
	WithRequestID(requestID string) LoggerService
	WithUserID(userID string) LoggerService
}

// LogField representa un campo de logging estructurado
// Esta estructura pertenece al dominio ya que representa conceptos de negocio
type LogField struct {
	Key   string
	Value interface{}
}

// LogLevel representa los niveles de logging
type LogLevel string

const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

// NewLogField crea un nuevo campo de logging
// Función auxiliar para facilitar la creación de campos
func NewLogField(key string, value interface{}) LogField {
	return LogField{
		Key:   key,
		Value: value,
	}
}

// Funciones auxiliares para crear campos comunes
func FieldUserID(userID string) LogField {
	return NewLogField("user_id", userID)
}

func FieldRequestID(requestID string) LogField {
	return NewLogField("request_id", requestID)
}

func FieldOperation(operation string) LogField {
	return NewLogField("operation", operation)
}

func FieldDuration(duration int64) LogField {
	return NewLogField("duration_ms", duration)
}

func FieldStatusCode(code int) LogField {
	return NewLogField("status_code", code)
}

func FieldMethod(method string) LogField {
	return NewLogField("method", method)
}

func FieldPath(path string) LogField {
	return NewLogField("path", path)
}

func FieldError(err error) LogField {
	return NewLogField("error", err.Error())
}
