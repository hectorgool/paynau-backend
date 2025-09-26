# PayNau Backend - Clean Architecture

Este proyecto implementa una API REST en Go siguiendo los principios de Clean Architecture con las capas: domain, application, infrastructure e interfaces.

## Estructura del Proyecto

```
paynau-backend/
├── cmd/
│   └── api/
│       └── main.go                 # Punto de entrada de la aplicación
├── internal/
│   ├── domain/
│   │   └── entities/               # Entidades del dominio
│   │       ├── product.go          # Modelo Product
│   │       └── order.go            # Modelo Order
│   ├── application/
│   │   └── repositories/           # Interfaces de repositorios
│   │       ├── product_repository.go
│   │       └── order_repository.go
│   ├── infrastructure/
│   │   ├── repositories/           # Implementaciones GORM
│   │   │   ├── gorm_product_repository.go
│   │   │   └── gorm_order_repository.go
│   │   └── container/              # Inyección de dependencias
│   │       └── container.go
│   └── interfaces/
│       └── http/
│           ├── handlers/           # Controladores HTTP
│           │   ├── product_handler.go
│           │   └── order_handler.go
│           └── routes/             # Configuración de rutas
│               └── routes.go
├── go.mod
├── go.sum
└── README.md
```

## Capas de Clean Architecture

### 1. Domain (Dominio)
- **Ubicación**: `internal/domain/entities/`
- **Responsabilidad**: Contiene las entidades de negocio y reglas de dominio
- **Modelos**:
  - `Product`: id, nombre, descripcion, precio, stock
  - `Order`: id, idProducto, cantidad, total, fecha

### 2. Application (Aplicación)
- **Ubicación**: `internal/application/repositories/`
- **Responsabilidad**: Define interfaces y casos de uso
- **Interfaces**:
  - `ProductRepository`: CRUD de productos
  - `OrderRepository`: Registro y consulta de órdenes

### 3. Infrastructure (Infraestructura)
- **Ubicación**: `internal/infrastructure/`
- **Responsabilidad**: Implementaciones concretas (base de datos, servicios externos)
- **Componentes**:
  - Repositorios GORM
  - Contenedor de dependencias

### 4. Interfaces (Interfaces)
- **Ubicación**: `internal/interfaces/http/`
- **Responsabilidad**: Controladores HTTP y configuración de rutas
- **Componentes**:
  - Handlers HTTP
  - Configuración de rutas

## API Endpoints

### Productos
- `POST /api/v1/products` - Crear producto
- `GET /api/v1/products` - Listar todos los productos
- `GET /api/v1/products/:id` - Obtener producto por ID
- `PUT /api/v1/products/:id` - Actualizar producto
- `DELETE /api/v1/products/:id` - Eliminar producto
- `GET /api/v1/products/search?name=...` - Buscar productos por nombre

### Órdenes
- `POST /api/v1/orders` - Crear orden
- `GET /api/v1/orders` - Listar todas las órdenes
- `GET /api/v1/orders/:id` - Obtener orden por ID
- `PUT /api/v1/orders/:id` - Actualizar orden
- `DELETE /api/v1/orders/:id` - Eliminar orden
- `GET /api/v1/orders/product/:productId` - Órdenes por producto
- `GET /api/v1/orders/date-range?start_date=2024-01-01&end_date=2024-12-31` - Órdenes por rango de fechas

### Utilidad
- `GET /health` - Estado de la API
- `GET /hola` - Endpoint de prueba

## Ejemplos de Uso

### Crear un Producto
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "nombre": "Laptop Gaming",
    "descripcion": "Laptop para gaming de alta gama",
    "precio": 1500.00,
    "stock": 10
  }'
```

### Crear una Orden
```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "id_producto": 1,
    "cantidad": 2
  }'
```

### Listar Productos
```bash
curl http://localhost:8080/api/v1/products
```

### Buscar Productos
```bash
curl "http://localhost:8080/api/v1/products/search?name=laptop"
```

## Tecnologías Utilizadas

- **Go 1.23**: Lenguaje de programación
- **Gin**: Framework web HTTP
- **GORM**: ORM para Go
- **MySQL**: Base de datos (configurada pero no implementada la conexión)

## Configuración

### Variables de Entorno
- `HOST_PORT`: Puerto del servidor (default: 8080)

### Base de Datos
El proyecto está configurado para usar MySQL con GORM, pero la conexión no está implementada según los requerimientos. Para conectar a una base de datos real:

1. Descomenta y configura la función `setupDatabase()` en `cmd/api/main.go`
2. Configura las credenciales de MySQL
3. Ejecuta las migraciones automáticas

## Ejecución

```bash
# Instalar dependencias
go mod tidy

# Ejecutar la aplicación
go run cmd/api/main.go

# O compilar y ejecutar
go build -o bin/api cmd/api/main.go
./bin/api
```

## Características de Clean Architecture

### Separación de Responsabilidades
- **Domain**: Lógica de negocio pura, independiente de frameworks
- **Application**: Casos de uso y interfaces
- **Infrastructure**: Implementaciones técnicas (GORM, MySQL)
- **Interfaces**: Adaptadores para HTTP

### Inversión de Dependencias
- Las capas internas no dependen de las externas
- Se usan interfaces para desacoplar implementaciones
- Inyección de dependencias centralizada

### Testabilidad
- Interfaces permiten fácil mocking
- Lógica de negocio aislada
- Cada capa puede probarse independientemente

### Mantenibilidad
- Código organizado por responsabilidades
- Fácil agregar nuevas funcionalidades
- Cambios en una capa no afectan otras

## Próximos Pasos

Para un entorno de producción, considerar:

1. Implementar conexión real a base de datos
2. Agregar validaciones de negocio
3. Implementar middleware de autenticación
4. Agregar logging estructurado
5. Implementar tests unitarios e integración
6. Configurar Docker para despliegue
7. Agregar documentación OpenAPI/Swagger
