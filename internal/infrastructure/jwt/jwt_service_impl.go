package jwt

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"paynau-backend/internal/domain/services"

	"github.com/golang-jwt/jwt/v4"
)

// jwtServiceImpl implementa JWTService
// Esta implementación está en la capa de infraestructura porque:
// 1. Depende de librerías externas (jwt/v4)
// 2. Maneja detalles técnicos de implementación
// 3. Puede ser reemplazada sin afectar la lógica de negocio
type jwtServiceImpl struct {
	secretKey string
	duration  time.Duration
}

// NewJWTService crea una nueva instancia del servicio JWT
// Principio de Inversión de Dependencias: retorna la interfaz, no la implementación
func NewJWTService(secretKey string, duration time.Duration) services.JWTService {
	if secretKey == "" {
		// Generar una clave secreta aleatoria si no se proporciona
		secretKey = generateRandomSecret()
	}

	return &jwtServiceImpl{
		secretKey: secretKey,
		duration:  duration,
	}
}

// GenerateToken genera un nuevo JWT token
// Principio de Responsabilidad Única: solo se encarga de generar tokens
func (j *jwtServiceImpl) GenerateToken(userID string) (string, error) {
	now := time.Now()

	// Generar un ID único para la request
	requestID, err := generateRequestID()
	if err != nil {
		return "", fmt.Errorf("error generando request ID: %w", err)
	}

	// Crear los claims personalizados
	claims := &services.JWTClaims{
		UserID:    userID,
		RequestID: requestID,
		IssuedAt:  now.Unix(),
		ExpiresAt: now.Add(j.duration).Unix(),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(j.duration)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "paynau-backend",
			Subject:   userID,
		},
	}

	// Crear el token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Firmar el token
	tokenString, err := token.SignedString([]byte(j.secretKey))
	if err != nil {
		return "", fmt.Errorf("error firmando token: %w", err)
	}

	return tokenString, nil
}

// ValidateToken valida un JWT token
// Principio de Responsabilidad Única: solo se encarga de validar tokens
func (j *jwtServiceImpl) ValidateToken(tokenString string) (*services.JWTClaims, error) {
	// Parsear el token
	token, err := jwt.ParseWithClaims(tokenString, &services.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Verificar el método de firma
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("método de firma inesperado: %v", token.Header["alg"])
		}
		return []byte(j.secretKey), nil
	})

	if err != nil {
		return nil, fmt.Errorf("error parseando token: %w", err)
	}

	// Verificar que el token sea válido
	if !token.Valid {
		return nil, fmt.Errorf("token inválido")
	}

	// Extraer los claims
	claims, ok := token.Claims.(*services.JWTClaims)
	if !ok {
		return nil, fmt.Errorf("claims inválidos")
	}

	// Verificar expiración manualmente (doble verificación)
	if time.Now().Unix() > claims.ExpiresAt {
		return nil, fmt.Errorf("token expirado")
	}

	return claims, nil
}

// GetSecretKey retorna la clave secreta (para testing principalmente)
func (j *jwtServiceImpl) GetSecretKey() string {
	return j.secretKey
}

// generateRandomSecret genera una clave secreta aleatoria
// Función auxiliar que encapsula la lógica de generación de secretos
func generateRandomSecret() string {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback a un secreto por defecto si falla la generación aleatoria
		return "paynau-default-secret-key-change-in-production"
	}
	return hex.EncodeToString(bytes)
}

// generateRequestID genera un ID único para la request
// Función auxiliar que encapsula la lógica de generación de IDs
func generateRequestID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
