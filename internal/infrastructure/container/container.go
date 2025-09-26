package container

import (
	"os"
	"time"

	"paynau-backend/internal/application/repositories"
	"paynau-backend/internal/application/services"
	domainServices "paynau-backend/internal/domain/services"
	infraJWT "paynau-backend/internal/infrastructure/jwt"
	infraLogger "paynau-backend/internal/infrastructure/logger"
	infraRepos "paynau-backend/internal/infrastructure/repositories"
	"paynau-backend/internal/interfaces/http/handlers"
	"paynau-backend/internal/interfaces/http/middleware"

	"gorm.io/gorm"
)

// Container contiene todas las dependencias de la aplicación
// Implementa el patrón de Inyección de Dependencias para:
// 1. Centralizar la creación de objetos
// 2. Gestionar el ciclo de vida de las dependencias
// 3. Facilitar testing mediante interfaces
// 4. Mantener bajo acoplamiento entre componentes
type Container struct {
	DB *gorm.DB

	// Domain Services (interfaces)
	JWTService    domainServices.JWTService
	LoggerService domainServices.LoggerService

	// Application Repositories (interfaces)
	ProductRepo repositories.ProductRepository
	OrderRepo   repositories.OrderRepository

	// Application Services (interfaces)
	ProductService services.ProductService
	OrderService   services.OrderService

	// HTTP Layer
	ProductHandler *handlers.ProductHandler
	OrderHandler   *handlers.OrderHandler
	JWTMiddleware  *middleware.JWTMiddleware
}

// NewContainer crea una nueva instancia del contenedor con todas las dependencias
// Principio de Inversión de Dependencias: las dependencias se inyectan desde el exterior
// Principio de Responsabilidad Única: solo se encarga de crear y conectar dependencias
func NewContainer(db *gorm.DB) (*Container, error) {
	// 1. Crear servicios de dominio (infraestructura)
	// El logger se configura basado en variables de entorno
	logLevel := getLogLevel()
	isDevelopment := getEnvironment() == "development"

	loggerService, err := infraLogger.NewZapLogger(logLevel, isDevelopment)
	if err != nil {
		return nil, err
	}

	// JWT service con configuración desde variables de entorno
	jwtSecret := os.Getenv("JWT_SECRET")
	jwtDuration := getJWTDuration()
	jwtService := infraJWT.NewJWTService(jwtSecret, jwtDuration)

	// 2. Crear repositorios (capa de infraestructura)
	// Principio de Inversión de Dependencias: retornan interfaces, no implementaciones
	productRepo := infraRepos.NewGormProductRepository(db)
	orderRepo := infraRepos.NewGormOrderRepository(db)

	// 3. Crear servicios de aplicación (casos de uso)
	// Estos servicios dependen de interfaces de repositorios, no de implementaciones concretas
	productService := services.NewProductService(productRepo)
	orderService := services.NewOrderService(orderRepo, productRepo, db)

	// 4. Crear handlers HTTP (capa de interfaces)
	// Los handlers dependen de servicios de aplicación, manteniendo la separación de capas
	productHandler := handlers.NewProductHandler(productService)
	orderHandler := handlers.NewOrderHandler(orderService)

	// 5. Crear middleware
	// El middleware depende de servicios de dominio
	jwtMiddleware := middleware.NewJWTMiddleware(jwtService, loggerService)

	// Log de inicialización exitosa
	loggerService.LogBusinessEvent("CONTAINER_INITIALIZED",
		domainServices.NewLogField("environment", getEnvironment()),
		domainServices.NewLogField("log_level", string(logLevel)),
		domainServices.NewLogField("jwt_duration_minutes", int(jwtDuration.Minutes())),
	)

	return &Container{
		DB:             db,
		JWTService:     jwtService,
		LoggerService:  loggerService,
		ProductRepo:    productRepo,
		OrderRepo:      orderRepo,
		ProductService: productService,
		OrderService:   orderService,
		ProductHandler: productHandler,
		OrderHandler:   orderHandler,
		JWTMiddleware:  jwtMiddleware,
	}, nil
}

// getLogLevel obtiene el nivel de logging desde variables de entorno
// Función auxiliar que encapsula la lógica de configuración
func getLogLevel() domainServices.LogLevel {
	level := os.Getenv("LOG_LEVEL")
	switch level {
	case "debug":
		return domainServices.LogLevelDebug
	case "info":
		return domainServices.LogLevelInfo
	case "warn":
		return domainServices.LogLevelWarn
	case "error":
		return domainServices.LogLevelError
	default:
		return domainServices.LogLevelInfo
	}
}

// getEnvironment obtiene el entorno de ejecución
// Función auxiliar para determinar configuraciones específicas del entorno
func getEnvironment() string {
	env := os.Getenv("ENVIRONMENT")
	if env == "" {
		env = os.Getenv("GO_ENV")
	}
	if env == "" {
		return "development"
	}
	return env
}

// getJWTDuration obtiene la duración del JWT desde variables de entorno
// Función auxiliar que maneja la configuración de JWT
func getJWTDuration() time.Duration {
	durationStr := os.Getenv("JWT_DURATION_MINUTES")
	if durationStr == "" {
		return 60 * time.Minute // 1 hora por defecto
	}

	if duration, err := time.ParseDuration(durationStr + "m"); err == nil {
		return duration
	}

	return 60 * time.Minute // Fallback a 1 hora
}

// GetLoggerWithContext crea un logger con contexto específico
// Método auxiliar para obtener loggers contextualizados
func (c *Container) GetLoggerWithContext(userID, requestID string) domainServices.LoggerService {
	return c.LoggerService.WithUserID(userID).WithRequestID(requestID)
}

// Shutdown realiza limpieza de recursos
// Método para cerrar conexiones y liberar recursos de manera ordenada
func (c *Container) Shutdown() error {
	c.LoggerService.Info("Shutting down container...")

	// Aquí se pueden agregar más operaciones de limpieza si es necesario
	// Por ejemplo, cerrar conexiones de cache, pools de conexiones, etc.

	return nil
}
