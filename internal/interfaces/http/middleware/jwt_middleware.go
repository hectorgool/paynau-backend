package middleware

import (
	"fmt"
	"strings"
	"time"

	"paynau-backend/internal/domain/services"
	"paynau-backend/internal/interfaces/http/utils"

	"github.com/gin-gonic/gin"
)

// JWTMiddleware maneja la autenticación JWT temporal
// Esta implementación está en la capa de interfaces porque:
// 1. Maneja detalles específicos del framework HTTP (Gin)
// 2. Se encarga de la lógica de middleware HTTP
// 3. Actúa como adaptador entre HTTP y los servicios de dominio
type JWTMiddleware struct {
	jwtService    services.JWTService
	loggerService services.LoggerService
}

// NewJWTMiddleware crea una nueva instancia del middleware JWT
// Principio de Inversión de Dependencias: depende de interfaces, no de implementaciones
func NewJWTMiddleware(jwtService services.JWTService, loggerService services.LoggerService) *JWTMiddleware {
	return &JWTMiddleware{
		jwtService:    jwtService,
		loggerService: loggerService,
	}
}

// RequireJWT middleware que genera o valida JWT para endpoints de productos y órdenes
// Principio de Responsabilidad Única: solo maneja autenticación JWT
func (m *JWTMiddleware) RequireJWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		// Verificar si la ruta requiere JWT (productos u órdenes)
		if !m.requiresJWT(c.Request.URL.Path) {
			c.Next()
			return
		}

		// Intentar obtener token del header Authorization
		authHeader := c.GetHeader("Authorization")

		var token string
		var userID string = "anonymous" // Usuario por defecto para requests sin login

		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			// Validar token existente
			token = strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := m.jwtService.ValidateToken(token)

			if err != nil {
				// Token inválido, generar uno nuevo
				m.loggerService.Warn("Token inválido, generando nuevo token",
					services.FieldError(err),
					services.FieldPath(c.Request.URL.Path),
					services.FieldMethod(c.Request.Method),
				)

				newToken, err := m.generateNewToken(userID)
				if err != nil {
					m.handleJWTError(c, "Error generando token", err)
					return
				}
				token = newToken
			} else {
				// Token válido, usar el userID del token
				userID = claims.UserID
				m.loggerService.Debug("Token válido encontrado",
					services.FieldUserID(userID),
					services.FieldRequestID(claims.RequestID),
				)
			}
		} else {
			// No hay token, generar uno nuevo
			m.loggerService.Info("No se encontró token, generando token temporal",
				services.FieldPath(c.Request.URL.Path),
				services.FieldMethod(c.Request.Method),
			)

			newToken, err := m.generateNewToken(userID)
			if err != nil {
				m.handleJWTError(c, "Error generando token temporal", err)
				return
			}
			token = newToken
		}

		// Parsear el token para obtener los claims
		claims, err := m.jwtService.ValidateToken(token)
		if err != nil {
			m.handleJWTError(c, "Error validando token generado", err)
			return
		}

		// Agregar información del token al contexto
		c.Set("jwt_token", token)
		c.Set("user_id", claims.UserID)
		c.Set("request_id", claims.RequestID)

		// Agregar token a la respuesta para que el cliente lo use en siguientes requests
		c.Header("X-JWT-Token", token)

		// Log del request con contexto JWT
		duration := time.Since(startTime).Milliseconds()
		m.loggerService.LogBusinessEvent("JWT_REQUEST_PROCESSED",
			services.FieldUserID(claims.UserID),
			services.FieldRequestID(claims.RequestID),
			services.FieldPath(c.Request.URL.Path),
			services.FieldMethod(c.Request.Method),
			services.FieldDuration(duration),
		)

		c.Next()
	}
}

// LoggingMiddleware middleware que registra todas las peticiones HTTP
// Principio de Responsabilidad Única: solo maneja logging de requests
func (m *JWTMiddleware) LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		// Procesar request
		c.Next()

		// Calcular duración
		duration := time.Since(startTime).Milliseconds()

		// Obtener información del contexto
		userID, _ := c.Get("user_id")
		requestID, _ := c.Get("request_id")

		userIDStr := "unknown"
		requestIDStr := "unknown"

		if uid, ok := userID.(string); ok {
			userIDStr = uid
		}
		if rid, ok := requestID.(string); ok {
			requestIDStr = rid
		}

		// Registrar la petición
		m.loggerService.LogRequest(
			c.Request.Method,
			c.Request.URL.Path,
			userIDStr,
			requestIDStr,
			c.Writer.Status(),
			duration,
		)
	}
}

// requiresJWT determina si una ruta requiere autenticación JWT
// Función auxiliar que encapsula la lógica de rutas protegidas
func (m *JWTMiddleware) requiresJWT(path string) bool {
	// Rutas que requieren JWT (productos y órdenes)
	protectedPaths := []string{
		"/api/v1/products",
		"/api/v1/orders",
	}

	for _, protectedPath := range protectedPaths {
		if strings.HasPrefix(path, protectedPath) {
			return true
		}
	}

	return false
}

// generateNewToken genera un nuevo token JWT
// Función auxiliar que encapsula la lógica de generación de tokens
func (m *JWTMiddleware) generateNewToken(userID string) (string, error) {
	token, err := m.jwtService.GenerateToken(userID)
	if err != nil {
		return "", fmt.Errorf("error generando token: %w", err)
	}

	m.loggerService.LogBusinessEvent("JWT_TOKEN_GENERATED",
		services.FieldUserID(userID),
		services.NewLogField("token_length", len(token)),
	)

	return token, nil
}

// handleJWTError maneja errores relacionados con JWT
// Función auxiliar que centraliza el manejo de errores JWT
func (m *JWTMiddleware) handleJWTError(c *gin.Context, message string, err error) {
	m.loggerService.LogError("JWT_ERROR", err,
		services.FieldPath(c.Request.URL.Path),
		services.FieldMethod(c.Request.Method),
		services.NewLogField("error_message", message),
	)

	utils.HandleError(c, fmt.Errorf("%s: %w", message, err))
	c.Abort()
}

// GetUserIDFromContext obtiene el user ID del contexto de Gin
// Función auxiliar para extraer información del contexto
func GetUserIDFromContext(c *gin.Context) string {
	if userID, exists := c.Get("user_id"); exists {
		if uid, ok := userID.(string); ok {
			return uid
		}
	}
	return "anonymous"
}

// GetRequestIDFromContext obtiene el request ID del contexto de Gin
// Función auxiliar para extraer información del contexto
func GetRequestIDFromContext(c *gin.Context) string {
	if requestID, exists := c.Get("request_id"); exists {
		if rid, ok := requestID.(string); ok {
			return rid
		}
	}
	return "unknown"
}

// GetJWTTokenFromContext obtiene el token JWT del contexto de Gin
// Función auxiliar para extraer el token del contexto
func GetJWTTokenFromContext(c *gin.Context) string {
	if token, exists := c.Get("jwt_token"); exists {
		if t, ok := token.(string); ok {
			return t
		}
	}
	return ""
}
