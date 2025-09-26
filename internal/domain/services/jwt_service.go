package services

import (
	"github.com/golang-jwt/jwt/v4"
)

// JWTService define la interfaz para el manejo de JWT
// Esta interfaz está en el dominio para mantener la inversión de dependencias
// Las capas superiores dependen de esta abstracción, no de implementaciones concretas
type JWTService interface {
	GenerateToken(userID string) (string, error)
	ValidateToken(tokenString string) (*JWTClaims, error)
	GetSecretKey() string
}

// JWTClaims representa los claims personalizados del JWT
// Esta estructura pertenece al dominio ya que representa conceptos de negocio
type JWTClaims struct {
	UserID    string `json:"user_id"`
	RequestID string `json:"request_id"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
	jwt.RegisteredClaims
}

// TokenValidationResult representa el resultado de validar un token
type TokenValidationResult struct {
	Valid  bool
	Claims *JWTClaims
	Error  error
}
