# Implementación de Principios SOLID y Clean Architecture

Este documento explica cómo se implementaron los principios SOLID y el desacoplamiento de frameworks externos en el proyecto PayNau Backend.

## 🏗️ Arquitectura General

El proyecto sigue **Clean Architecture** con las siguientes capas:

```
┌─────────────────────────────────────────────────────────────┐
│                    INTERFACES LAYER                         │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────┐ │
│  │   HTTP Routes   │  │   Middleware    │  │  Handlers   │ │
│  │   (Gin)         │  │   (JWT/Log)     │  │   (HTTP)    │ │
│  └─────────────────┘  └─────────────────┘  └─────────────┘ │
└─────────────────────────────────────────────────────────────┘
                              │
┌─────────────────────────────────────────────────────────────┐
│                   APPLICATION LAYER                         │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────┐ │
│  │    Services     │  │  Repositories   │  │ Validation  │ │
│  │ (Use Cases)     │  │ (Interfaces)    │  │   Logic     │ │
│  └─────────────────┘  └─────────────────┘  └─────────────┘ │
└─────────────────────────────────────────────────────────────┘
                              │
┌─────────────────────────────────────────────────────────────┐
│                     DOMAIN LAYER                            │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────┐ │
│  │    Entities     │  │    Services     │  │   Errors    │ │
│  │  (Business)     │  │ (Interfaces)    │  │ (Business)  │ │
│  └─────────────────┘  └─────────────────┘  └─────────────┘ │
└─────────────────────────────────────────────────────────────┘
                              │
┌─────────────────────────────────────────────────────────────┐
│                 INFRASTRUCTURE LAYER                        │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────┐ │
│  │   Database      │  │    Logging      │  │     JWT     │ │
│  │   (GORM)        │  │    (Zap)        │  │ (jwt/v4)    │ │
│  └─────────────────┘  └─────────────────┘  └─────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

## 🎯 Principios SOLID Implementados

### 1. **S**ingle Responsibility Principle (SRP)

**Cada clase tiene una única responsabilidad:**

#### ✅ Ejemplos de SRP:

```go
// ❌ ANTES: Handler con múltiples responsabilidades
type ProductHandler struct {
    // Manejo HTTP + Validación + Logging + JWT + Base de datos
}

// ✅ DESPUÉS: Responsabilidades separadas
type ProductHandler struct {
    productService services.ProductService // Solo manejo HTTP
}

type ProductService struct {
    productRepo repositories.ProductRepository // Solo lógica de negocio
}

type GormProductRepository struct {
    db *gorm.DB // Solo acceso a datos
}

type JWTMiddleware struct {
    jwtService services.JWTService // Solo autenticación JWT
}
```

#### 📁 Separación por archivos:
- `product_handler.go` - Solo manejo de peticiones HTTP
- `product_service.go` - Solo lógica de negocio de productos
- `gorm_product_repository.go` - Solo acceso a datos con GORM
- `jwt_middleware.go` - Solo autenticación JWT
- `zap_logger.go` - Solo logging con Zap

### 2. **O**pen/Closed Principle (OCP)

**Abierto para extensión, cerrado para modificación:**

#### ✅ Extensibilidad sin modificación:

```go
// ✅ Interfaz estable (cerrada para modificación)
type LoggerService interface {
    Info(message string, fields ...LogField)
    Error(message string, err error, fields ...LogField)
    WithFields(fields ...LogField) LoggerService // Abierto para extensión
}

// ✅ Nuevas implementaciones sin modificar código existente
type ZapLoggerImpl struct { /* implementación con Zap */ }
type LogrusLoggerImpl struct { /* nueva implementación con Logrus */ }

// ✅ Extensión de funcionalidad
func (z *zapLoggerImpl) WithRequestID(requestID string) LoggerService {
    return z.WithFields(FieldRequestID(requestID)) // Extiende sin modificar
}
```

### 3. **L**iskov Substitution Principle (LSP)

**Las implementaciones deben ser intercambiables:**

#### ✅ Intercambiabilidad garantizada:

```go
// ✅ Cualquier implementación de JWTService es intercambiable
type JWTService interface {
    GenerateToken(userID string) (string, error)
    ValidateToken(tokenString string) (*JWTClaims, error)
}

// ✅ Implementación con jwt/v4
type jwtServiceImpl struct { /* implementación */ }

// ✅ Posible implementación alternativa (ej: con Paseto)
type pasetoServiceImpl struct { /* implementación alternativa */ }

// ✅ El middleware funciona con cualquier implementación
func NewJWTMiddleware(jwtService services.JWTService, ...) *JWTMiddleware {
    // No depende de implementación específica
}
```

### 4. **I**nterface Segregation Principle (ISP)

**Interfaces específicas y cohesivas:**

#### ✅ Interfaces segregadas:

```go
// ❌ ANTES: Interfaz monolítica
type MegaService interface {
    // Productos
    CreateProduct(product *Product) error
    GetProduct(id uint) (*Product, error)
    // Órdenes  
    CreateOrder(order *Order) error
    GetOrder(id uint) (*Order, error)
    // Logging
    LogInfo(message string)
    LogError(err error)
    // JWT
    GenerateToken(userID string) (string, error)
}

// ✅ DESPUÉS: Interfaces específicas
type ProductService interface {
    CreateProduct(ctx context.Context, product *entities.Product) error
    GetProductByID(ctx context.Context, id uint) (*entities.Product, error)
    // Solo métodos relacionados con productos
}

type OrderService interface {
    CreateOrder(ctx context.Context, order *entities.Order) error
    GetOrderByID(ctx context.Context, id uint) (*entities.Order, error)
    // Solo métodos relacionados con órdenes
}

type LoggerService interface {
    Info(message string, fields ...LogField)
    Error(message string, err error, fields ...LogField)
    // Solo métodos de logging
}
```

### 5. **D**ependency Inversion Principle (DIP)

**Depender de abstracciones, no de concreciones:**

#### ✅ Inversión de dependencias:

```go
// ✅ Capas superiores dependen de interfaces (abstracciones)
type ProductHandler struct {
    productService services.ProductService // Interfaz, no implementación
}

type ProductService struct {
    productRepo repositories.ProductRepository // Interfaz, no GORM
}

// ✅ Inyección de dependencias en el contenedor
func NewContainer(db *gorm.DB) (*Container, error) {
    // Crear implementaciones concretas
    loggerService := infraLogger.NewZapLogger(...)
    jwtService := infraJWT.NewJWTService(...)
    productRepo := infraRepos.NewGormProductRepository(db)
    
    // Inyectar interfaces, no implementaciones
    productService := services.NewProductService(productRepo)
    productHandler := handlers.NewProductHandler(productService)
    
    return &Container{
        LoggerService: loggerService, // Interfaz
        JWTService:    jwtService,    // Interfaz
        // ...
    }
}
```

## 🔌 Desacoplamiento de Frameworks Externos

### 1. **Capa de Dominio - Libre de Frameworks**

```go
// ✅ Dominio puro - Sin dependencias externas
package entities

type Product struct {
    ID          uint      `json:"id"`
    Nombre      string    `json:"nombre"`
    Descripcion string    `json:"descripcion"`
    Precio      float64   `json:"precio"`
    Stock       int       `json:"stock"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
    // Sin tags de GORM, sin dependencias de Gin
}

// ✅ Servicios de dominio - Solo interfaces
type JWTService interface {
    GenerateToken(userID string) (string, error)
    ValidateToken(tokenString string) (*JWTClaims, error)
    // Sin dependencia de jwt/v4 en la interfaz
}
```

### 2. **Capa de Aplicación - Lógica de Negocio Pura**

```go
// ✅ Servicios de aplicación - Sin frameworks
type ProductService interface {
    CreateProduct(ctx context.Context, product *entities.Product) error
    // Sin dependencia de Gin, GORM, o cualquier framework
}

type productService struct {
    productRepo repositories.ProductRepository // Interfaz, no GORM
}

func (s *productService) CreateProduct(ctx context.Context, product *entities.Product) error {
    // Validaciones de negocio puras
    if validationErrors := validation.ValidateProduct(product); validation.HasValidationErrors(validationErrors) {
        return validationErrors[0]
    }
    
    // Delegación a repositorio (interfaz)
    return s.productRepo.Create(ctx, product)
}
```

### 3. **Capa de Infraestructura - Implementaciones Concretas**

```go
// ✅ Implementaciones específicas de frameworks
type gormProductRepository struct {
    db *gorm.DB // Dependencia de GORM encapsulada
}

type zapLoggerImpl struct {
    logger *zap.Logger // Dependencia de Zap encapsulada
}

type jwtServiceImpl struct {
    secretKey string
    duration  time.Duration
    // Dependencia de jwt/v4 encapsulada en métodos
}
```

### 4. **Capa de Interfaces - Adaptadores HTTP**

```go
// ✅ Adaptadores para frameworks HTTP
type ProductHandler struct {
    productService services.ProductService // Depende de interfaz de aplicación
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
    // Adaptación de Gin Context a tipos de dominio
    var product entities.Product
    if err := c.ShouldBindJSON(&product); err != nil {
        utils.HandleError(c, errors.NewBadRequestError(err.Error()))
        return
    }
    
    // Llamada a servicio de aplicación (sin Gin)
    if err := h.productService.CreateProduct(c.Request.Context(), &product); err != nil {
        utils.HandleError(c, err)
        return
    }
    
    // Adaptación de respuesta a Gin
    utils.SendCreated(c, product)
}
```

## 🔄 Beneficios del Desacoplamiento

### 1. **Testabilidad**
```go
// ✅ Fácil testing con mocks
func TestProductService_CreateProduct(t *testing.T) {
    mockRepo := &MockProductRepository{}
    service := NewProductService(mockRepo)
    
    // Test sin dependencias de GORM, Gin, etc.
    err := service.CreateProduct(context.Background(), &product)
    assert.NoError(t, err)
}
```

### 2. **Intercambiabilidad de Frameworks**
```go
// ✅ Cambiar de Zap a Logrus sin afectar lógica de negocio
func NewContainer(db *gorm.DB) (*Container, error) {
    // Cambio: de Zap a Logrus
    // loggerService := infraLogger.NewZapLogger(...)
    loggerService := infraLogger.NewLogrusLogger(...)
    
    // El resto del código no cambia
    productService := services.NewProductService(productRepo)
    // ...
}
```

### 3. **Evolución Independiente**
- **Dominio**: Evoluciona con reglas de negocio
- **Aplicación**: Evoluciona con casos de uso
- **Infraestructura**: Evoluciona con tecnologías
- **Interfaces**: Evoluciona con protocolos de comunicación

## 🎯 Patrones de Diseño Implementados

### 1. **Dependency Injection**
```go
// Container centraliza la creación e inyección de dependencias
type Container struct {
    JWTService    domainServices.JWTService
    LoggerService domainServices.LoggerService
    // ...
}
```

### 2. **Repository Pattern**
```go
// Abstracción de acceso a datos
type ProductRepository interface {
    Create(ctx context.Context, product *entities.Product) error
    GetByID(ctx context.Context, id uint) (*entities.Product, error)
}
```

### 3. **Service Layer Pattern**
```go
// Encapsulación de lógica de negocio
type ProductService interface {
    CreateProduct(ctx context.Context, product *entities.Product) error
}
```

### 4. **Adapter Pattern**
```go
// Adaptación entre capas
type ProductHandler struct {
    productService services.ProductService // Adapta HTTP a servicios
}
```

## 🚀 Resultado Final

### ✅ Logros Alcanzados:

1. **Mantenibilidad**: Código organizado por responsabilidades
2. **Testabilidad**: Interfaces permiten fácil mocking
3. **Flexibilidad**: Frameworks intercambiables sin afectar lógica
4. **Escalabilidad**: Nuevas funcionalidades sin modificar código existente
5. **Legibilidad**: Separación clara de conceptos y responsabilidades

### 🔧 Tecnologías Desacopladas:

- **HTTP Framework**: Gin (intercambiable por Fiber, Echo, etc.)
- **ORM**: GORM (intercambiable por SQL puro, MongoDB, etc.)
- **Logging**: Zap (intercambiable por Logrus, etc.)
- **JWT**: golang-jwt/jwt/v4 (intercambiable por Paseto, etc.)
- **Validation**: Custom (intercambiable por validator, etc.)

La arquitectura resultante es **robusta**, **mantenible** y **preparada para el futuro**.
