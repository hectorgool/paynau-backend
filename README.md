# PayNau Backend - Clean Architecture

Este proyecto implementa una API REST en Go siguiendo los principios de Clean Architecture con las capas: domain, application, infrastructure e interfaces. Incluye manejo seguro de inventario con transacciones, documentación Swagger y soporte completo para Docker.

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
│   │   ├── repositories/           # Interfaces de repositorios
│   │   │   ├── product_repository.go
│   │   │   └── order_repository.go
│   │   └── services/               # Servicios de aplicación (lógica de negocio)
│   │       ├── product_service.go
│   │       └── order_service.go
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
├── docs/                           # Documentación Swagger generada
├── docker-compose.yml              # Configuración Docker Compose
├── .env                           # Variables de entorno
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
- **MySQL**: Base de datos relacional
- **Docker & Docker Compose**: Containerización y orquestación
- **Swagger/OpenAPI**: Documentación de API
- **Air**: Hot reload para desarrollo

## Nuevas Características Implementadas

### 🔒 Manejo Seguro de Inventario
- **Transacciones ACID**: Uso de transacciones de base de datos para operaciones críticas
- **Bloqueo Optimista**: `SELECT ... FOR UPDATE` para prevenir condiciones de carrera
- **Prevención de Overselling**: Verificación atómica de stock antes de crear órdenes
- **Rollback Automático**: Reversión automática en caso de errores

### 🏗️ Servicios de Aplicación
- **Separación de Responsabilidades**: Lógica de negocio separada de controladores HTTP
- **Validaciones de Negocio**: Validaciones centralizadas en la capa de servicios
- **Manejo de Errores**: Errores descriptivos y contextuales
- **Independencia de Infraestructura**: Servicios desacoplados de detalles técnicos

### 📚 Documentación Swagger
- **Documentación Automática**: Generada automáticamente desde anotaciones en código
- **Interfaz Interactiva**: Swagger UI disponible en `/swagger/index.html`
- **Esquemas Completos**: Documentación completa de requests y responses
- **Ejemplos de Uso**: Ejemplos integrados para cada endpoint

## Configuración

### Variables de Entorno (.env)
```env
# Base de datos MySQL
MYSQL_ROOT_PASSWORD=asdf
MYSQL_USER=paynauuser
MYSQL_PASSWORD=asdf
MYSQL_HOST=db
MYSQL_PORT=3306
MYSQL_PORT_DOCKER=3306
MYSQL_DATABASE=paynaudb
MYSQL_CHARSET=utf8mb4
MYSQL_PARSETIME=True
MYSQL_LOC=Local

# Servidor API
HOST_PORT=8080
HOST_PORT_DOCKER=8080
```

## Ejecución con Docker Compose (Recomendado)

### Prerrequisitos
- Docker
- Docker Compose

### Pasos para ejecutar

1. **Clonar el repositorio**
```bash
git clone <repository-url>
cd paynau-backend
```

2. **Verificar archivo .env**
```bash
# El archivo .env ya está configurado con los valores correctos
cat .env
```

3. **Construir y ejecutar los servicios**
```bash
# Construir e iniciar todos los servicios
docker-compose up --build

# O ejecutar en segundo plano
docker-compose up --build -d
```

4. **Verificar que los servicios estén funcionando**
```bash
# Ver logs de la API
docker-compose logs api

# Ver logs de MySQL
docker-compose logs db

# Ver estado de los servicios
docker-compose ps
```

5. **Acceder a la aplicación**
- **API**: http://localhost:8080
- **Swagger UI**: http://localhost:8080/swagger/index.html
- **Health Check**: http://localhost:8080/health
- **Endpoint de prueba**: http://localhost:8080/hola

### Comandos útiles de Docker Compose

```bash
# Detener servicios
docker-compose down

# Detener y eliminar volúmenes (¡CUIDADO: elimina datos de BD!)
docker-compose down -v

# Reconstruir solo la API
docker-compose build api

# Ver logs en tiempo real
docker-compose logs -f api

# Ejecutar comandos dentro del contenedor de la API
docker-compose exec api sh

# Reiniciar un servicio específico
docker-compose restart api
```

## Ejecución Local (Sin Docker)

### Prerrequisitos
- Go 1.23+
- MySQL 8.0+
- Swag CLI: `go install github.com/swaggo/swag/cmd/swag@latest`

### Pasos

1. **Configurar MySQL local**
```sql
CREATE DATABASE paynaudb;
CREATE USER 'paynauuser'@'localhost' IDENTIFIED BY 'asdf';
GRANT ALL PRIVILEGES ON paynaudb.* TO 'paynauuser'@'localhost';
FLUSH PRIVILEGES;
```

2. **Actualizar variables de entorno**
```bash
# Cambiar MYSQL_HOST en .env
MYSQL_HOST=localhost
```

3. **Instalar dependencias y generar documentación**
```bash
go mod tidy
swag init -g cmd/api/main.go
```

4. **Ejecutar la aplicación**
```bash
go run cmd/api/main.go
```

## Desarrollo

### Hot Reload con Air
El proyecto incluye configuración para hot reload usando Air:

```bash
# Instalar Air
go install github.com/air-verse/air@latest

# Ejecutar con hot reload
air
```

### Regenerar Documentación Swagger
```bash
swag init -g cmd/api/main.go
```

### Estructura de Base de Datos
Las tablas se crean automáticamente mediante migraciones de GORM:

- **products**: Almacena información de productos
- **orders**: Almacena órdenes con referencia a productos

## Pruebas de la API

### Usando curl

```bash
# Crear un producto
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "nombre": "Laptop Gaming",
    "descripcion": "Laptop para gaming de alta gama",
    "precio": 1500.00,
    "stock": 10
  }'

# Crear una orden (verifica stock automáticamente)
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "id_producto": 1,
    "cantidad": 2
  }'

# Listar productos
curl http://localhost:8080/api/v1/products

# Verificar stock actualizado
curl http://localhost:8080/api/v1/products/1
```

### Usando Swagger UI
1. Abrir http://localhost:8080/swagger/index.html
2. Explorar y probar todos los endpoints interactivamente
3. Ver esquemas de datos y ejemplos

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
