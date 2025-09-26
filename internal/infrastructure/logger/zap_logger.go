package logger

import (
	"time"

	"paynau-backend/internal/domain/services"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// zapLoggerImpl implementa LoggerService usando Zap
// Esta implementación está en la capa de infraestructura porque:
// 1. Depende de librerías externas (zap)
// 2. Maneja detalles técnicos de configuración
// 3. Puede ser reemplazada sin afectar la lógica de negocio
type zapLoggerImpl struct {
	logger *zap.Logger
	fields []zap.Field
}

// NewZapLogger crea una nueva instancia del logger con Zap
// Principio de Inversión de Dependencias: retorna la interfaz, no la implementación
func NewZapLogger(level services.LogLevel, isDevelopment bool) (services.LoggerService, error) {
	var config zap.Config

	if isDevelopment {
		config = zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	} else {
		config = zap.NewProductionConfig()
		config.EncoderConfig.TimeKey = "timestamp"
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	}

	// Configurar el nivel de logging
	switch level {
	case services.LogLevelDebug:
		config.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	case services.LogLevelInfo:
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	case services.LogLevelWarn:
		config.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
	case services.LogLevelError:
		config.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	logger, err := config.Build()
	if err != nil {
		return nil, err
	}

	return &zapLoggerImpl{
		logger: logger,
		fields: make([]zap.Field, 0),
	}, nil
}

// Info registra un mensaje informativo
// Principio de Responsabilidad Única: solo maneja logging de nivel info
func (z *zapLoggerImpl) Info(message string, fields ...services.LogField) {
	zapFields := z.convertFields(fields...)
	allFields := append(z.fields, zapFields...)
	z.logger.Info(message, allFields...)
}

// Error registra un mensaje de error
// Principio de Responsabilidad Única: solo maneja logging de errores
func (z *zapLoggerImpl) Error(message string, err error, fields ...services.LogField) {
	zapFields := z.convertFields(fields...)
	allFields := append(z.fields, zapFields...)
	allFields = append(allFields, zap.Error(err))
	z.logger.Error(message, allFields...)
}

// Debug registra un mensaje de debug
func (z *zapLoggerImpl) Debug(message string, fields ...services.LogField) {
	zapFields := z.convertFields(fields...)
	allFields := append(z.fields, zapFields...)
	z.logger.Debug(message, allFields...)
}

// Warn registra un mensaje de advertencia
func (z *zapLoggerImpl) Warn(message string, fields ...services.LogField) {
	zapFields := z.convertFields(fields...)
	allFields := append(z.fields, zapFields...)
	z.logger.Warn(message, allFields...)
}

// LogRequest registra información de una petición HTTP
// Método especializado que encapsula la lógica de logging de requests
func (z *zapLoggerImpl) LogRequest(method, path, userID, requestID string, statusCode int, duration int64) {
	fields := []zap.Field{
		zap.String("method", method),
		zap.String("path", path),
		zap.String("user_id", userID),
		zap.String("request_id", requestID),
		zap.Int("status_code", statusCode),
		zap.Int64("duration_ms", duration),
		zap.String("type", "http_request"),
	}

	allFields := append(z.fields, fields...)

	// Determinar el nivel de log basado en el código de estado
	if statusCode >= 500 {
		z.logger.Error("HTTP Request", allFields...)
	} else if statusCode >= 400 {
		z.logger.Warn("HTTP Request", allFields...)
	} else {
		z.logger.Info("HTTP Request", allFields...)
	}
}

// LogError registra un error con contexto de operación
// Método especializado para errores de negocio
func (z *zapLoggerImpl) LogError(operation string, err error, fields ...services.LogField) {
	zapFields := z.convertFields(fields...)
	allFields := append(z.fields, zapFields...)
	allFields = append(allFields,
		zap.String("operation", operation),
		zap.Error(err),
		zap.String("type", "business_error"),
	)
	z.logger.Error("Business Error", allFields...)
}

// LogBusinessEvent registra un evento de negocio
// Método especializado para eventos importantes del dominio
func (z *zapLoggerImpl) LogBusinessEvent(event string, fields ...services.LogField) {
	zapFields := z.convertFields(fields...)
	allFields := append(z.fields, zapFields...)
	allFields = append(allFields,
		zap.String("event", event),
		zap.String("type", "business_event"),
		zap.Time("timestamp", time.Now()),
	)
	z.logger.Info("Business Event", allFields...)
}

// WithFields crea un nuevo logger con campos adicionales
// Principio Abierto/Cerrado: permite extender funcionalidad sin modificar código existente
func (z *zapLoggerImpl) WithFields(fields ...services.LogField) services.LoggerService {
	zapFields := z.convertFields(fields...)
	newFields := append(z.fields, zapFields...)

	return &zapLoggerImpl{
		logger: z.logger,
		fields: newFields,
	}
}

// WithRequestID crea un nuevo logger con request ID
func (z *zapLoggerImpl) WithRequestID(requestID string) services.LoggerService {
	return z.WithFields(services.FieldRequestID(requestID))
}

// WithUserID crea un nuevo logger con user ID
func (z *zapLoggerImpl) WithUserID(userID string) services.LoggerService {
	return z.WithFields(services.FieldUserID(userID))
}

// convertFields convierte campos del dominio a campos de Zap
// Función auxiliar que encapsula la lógica de conversión
// Principio de Responsabilidad Única: solo se encarga de convertir tipos
func (z *zapLoggerImpl) convertFields(fields ...services.LogField) []zap.Field {
	zapFields := make([]zap.Field, len(fields))

	for i, field := range fields {
		switch v := field.Value.(type) {
		case string:
			zapFields[i] = zap.String(field.Key, v)
		case int:
			zapFields[i] = zap.Int(field.Key, v)
		case int64:
			zapFields[i] = zap.Int64(field.Key, v)
		case float64:
			zapFields[i] = zap.Float64(field.Key, v)
		case bool:
			zapFields[i] = zap.Bool(field.Key, v)
		case time.Time:
			zapFields[i] = zap.Time(field.Key, v)
		case error:
			zapFields[i] = zap.String(field.Key, v.Error())
		default:
			zapFields[i] = zap.Any(field.Key, v)
		}
	}

	return zapFields
}
