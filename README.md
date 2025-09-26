# PayNau Backend API

API REST para gestión de productos y órdenes desarrollada con **Clean Architecture**, **Go**, **Gin**, **GORM**, **JWT** y **MySQL**.

## 🏗️ Arquitectura

Este proyecto implementa **Clean Architecture** con las siguientes capas:

- **Domain**: Entidades de negocio, interfaces de servicios, errores y validaciones
- **Application**: Casos de uso, servicios de aplicación e interfaces de repositorios
- **Infrastructure**: Implementaciones concretas (GORM, Zap Logger, JWT)
- **Interfaces**: Controladores HTTP, middleware y rutas (Gin)

## 🚀 Características

### ✅ Funcionalidades Implementadas
- ✅ **CRUD completo** de productos y órdenes
- ✅ **JWT automático** temporal por request (sin login requerido)
- ✅ **Logging estructurado** con Zap (JSON logs)
- ✅ **Validaciones robustas** con mensajes descriptivos
- ✅ **Manejo de errores** con códigos HTTP apropiados
- ✅ **CORS configurado** para frontend Next.js
- ✅ **Swagger/OpenAPI** documentación automática
- ✅ **Principios SOLID** y desacoplamiento de frameworks
- ✅ **Pruebas unitarias** con testify y mocks
- ✅ **Docker** y docker-compose listos para producción

### 🔐 Sistema JWT
- **Generación automática**: Tokens temporales para endpoints de productos/órdenes
- **Sin autenticación**: Funciona con usuarios anónimos
- **Headers de respuesta**: Token incluido en `X-JWT-Token`
- **Validación inteligente**: Reutiliza tokens válidos, genera nuevos cuando expiran

### 📊 Logging Avanzado
- **Zap Logger**: Alto rendimiento con campos estructurados
- **Contexto enriquecido**: User ID, Request ID, duración, método HTTP
- **Niveles configurables**: DEBUG, INFO, WARN, ERROR
- **Eventos de negocio**: Logging específico del dominio

## 📋 Requisitos Previos

- **Docker** y **Docker Compose**
- **Go 1.21+** (para desarrollo local)
- **MySQL 8.0+** (servidor local en localhost)

## 🐳 Ejecución con Docker

### 1. Clonar el Repositorio
```bash
git clone <repository-url>
cd paynau-backend
```

### 2. Configurar MySQL Local
Antes de ejecutar la API, asegúrate de tener MySQL ejecutándose en localhost:

```bash
# Instalar MySQL (Ubuntu/Debian)
sudo apt update
sudo apt install mysql-server

# Iniciar MySQL
sudo systemctl start mysql
sudo systemctl enable mysql

# Crear base de datos y usuario
sudo mysql -u root -p
```

```sql
-- Crear base de datos
CREATE DATABASE paynaudb CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- Crear usuario
CREATE USER 'paynauuser'@'localhost' IDENTIFIED BY 'asdf';

-- Otorgar permisos
GRANT ALL PRIVILEGES ON paynaudb.* TO 'paynauuser'@'localhost';
FLUSH PRIVILEGES;

-- Salir
EXIT;
```

### 3. Configurar Variables de Entorno
El archivo `.env` ya está configurado para usar MySQL local:

```env
# Base de datos MySQL (localhost)
MYSQL_ROOT_PASSWORD=asdf
MYSQL_USER=paynauuser
MYSQL_PASSWORD=asdf
MYSQL_HOST=localhost
MYSQL_PORT=3306
MYSQL_DATABASE=paynaudb
MYSQL_CHARSET=utf8mb4
MYSQL_PARSETIME=True
MYSQL_LOC=Local

# Servidor API
HOST_PORT=8080
HOST_PORT_DOCKER=8080

# JWT Configuration (opcional - agregar si necesitas)
JWT_SECRET=your-super-secret-jwt-key-change-in-production
JWT_DURATION_MINUTES=60

# Logging Configuration (opcional - agregar si necesitas)
LOG_LEVEL=info
ENVIRONMENT=production
```

### 4. Ejecutar con Docker Compose
```bash
# Construir y ejecutar la API
docker-compose up --build

# Ejecutar en segundo plano
docker-compose up -d --build

# Ver logs en tiempo real
docker-compose logs -f api

# Detener servicios
docker-compose down
```

### 5. Verificar que la API está funcionando
```bash
# Health check
curl http://localhost:8080/health

# Endpoint de prueba
curl http://localhost:8080/hola

# Documentación Swagger
open http://localhost:8080/swagger/index.html
```

## 🧪 Pruebas Unitarias

### Ejecutar todas las pruebas
```bash
# Dentro del contenedor
docker-compose exec api go test ./...

# Con coverage
docker-compose exec api go test -cover ./...

# Coverage detallado
docker-compose exec api go test -coverprofile=coverage.out ./...
docker-compose exec api go tool cover -html=coverage.out -o coverage.html
```

### Ejecutar pruebas específicas
```bash
# Solo pruebas de ProductService
docker-compose exec api go test ./internal/application/services -run TestProductService

# Solo pruebas de OrderService
docker-compose exec api go test ./internal/application/services -run TestOrderService

# Pruebas con verbose
docker-compose exec api go test -v ./internal/application/services
```

## 📡 Testing de Endpoints

### 🔐 Importante: JWT Automático
Todos los endpoints de productos y órdenes generan automáticamente un JWT temporal. El token se incluye en el header `X-JWT-Token` de la respuesta.

### 📦 Endpoints de Productos

#### 1. Crear Producto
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

**Respuesta exitosa (201):**
```json
{
  "success": true,
  "data": {
    "id": 1,
    "nombre": "Laptop Gaming",
    "descripcion": "Laptop para gaming de alta gama",
    "precio": 1500.00,
    "stock": 10,
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  },
  "message": "Producto creado exitosamente"
}
```

#### 2. Obtener Todos los Productos
```bash
curl -X GET http://localhost:8080/api/v1/products
```

#### 3. Obtener Producto por ID
```bash
curl -X GET http://localhost:8080/api/v1/products/1
```

#### 4. Actualizar Producto
```bash
curl -X PUT http://localhost:8080/api/v1/products/1 \
  -H "Content-Type: application/json" \
  -d '{
    "nombre": "Laptop Gaming Pro",
    "descripcion": "Laptop gaming profesional actualizada",
    "precio": 1800.00,
    "stock": 8
  }'
```

#### 5. Buscar Productos por Nombre
```bash
curl -X GET "http://localhost:8080/api/v1/products/search?name=gaming"
```

#### 6. Eliminar Producto
```bash
curl -X DELETE http://localhost:8080/api/v1/products/1
```

### 🛒 Endpoints de Órdenes

#### 1. Crear Orden
```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "id_producto": 1,
    "cantidad": 2
  }'
```

**Respuesta exitosa (201):**
```json
{
  "success": true,
  "data": {
    "id": 1,
    "id_producto": 1,
    "cantidad": 2,
    "total": 3000.00,
    "fecha": "2024-01-15T10:35:00Z"
  },
  "message": "Orden creada exitosamente"
}
```

#### 2. Obtener Todas las Órdenes
```bash
curl -X GET http://localhost:8080/api/v1/orders
```

#### 3. Obtener Orden por ID
```bash
curl -X GET http://localhost:8080/api/v1/orders/1
```

#### 4. Obtener Órdenes por Producto
```bash
curl -X GET http://localhost:8080/api/v1/orders/product/1
```

#### 5. Obtener Órdenes por Rango de Fechas
```bash
curl -X GET "http://localhost:8080/api/v1/orders/date-range?start_date=2024-01-01&end_date=2024-12-31"
```

#### 6. Eliminar Orden (restaura stock)
```bash
curl -X DELETE http://localhost:8080/api/v1/orders/1
```

### 🔄 Usando JWT Token en Requests Subsecuentes

Después del primer request, puedes usar el token JWT devuelto:

```bash
# 1. Primer request - obtiene token automáticamente
RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{"nombre": "Test Product", "precio": 100.00, "stock": 5}')

# 2. Extraer token del header X-JWT-Token
TOKEN=$(echo "$RESPONSE" | grep -i "x-jwt-token" | cut -d' ' -f2)

# 3. Usar token en siguientes requests
curl -X GET http://localhost:8080/api/v1/products \
  -H "Authorization: Bearer $TOKEN"
```

### ❌ Casos de Error

#### Stock Insuficiente
```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "id_producto": 1,
    "cantidad": 999
  }'
```

**Respuesta (409 Conflict):**
```json
{
  "success": false,
  "error": {
    "type": "CONFLICT_ERROR",
    "message": "Stock insuficiente para el producto. Disponible: 10, Solicitado: 999",
    "field": "cantidad"
  }
}
```

#### Producto No Encontrado
```bash
curl -X GET http://localhost:8080/api/v1/products/999
```

**Respuesta (404 Not Found):**
```json
{
  "success": false,
  "error": {
    "type": "NOT_FOUND_ERROR",
    "message": "Producto no encontrado con ID: 999"
  }
}
```

#### Validación de Datos
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "nombre": "",
    "precio": -100
  }'
```

**Respuesta (400 Bad Request):**
```json
{
  "success": false,
  "error": {
    "type": "VALIDATION_ERROR",
    "message": "El nombre del producto es requerido",
    "field": "nombre"
  }
}
```

## 🌐 Integración con Frontend Next.js

### Configuración CORS
La API está configurada para aceptar requests desde:
- `http://localhost:3000` (Next.js dev)
- `http://localhost:3001` (Next.js alternativo)
- `https://your-frontend-domain.com` (producción)

### Headers Importantes
- **Authorization**: `Bearer <jwt-token>` (opcional, se genera automáticamente)
- **Content-Type**: `application/json`
- **X-JWT-Token**: Token JWT devuelto por la API (usar en siguientes requests)

### Ejemplo de Integración Next.js

```typescript
// lib/api.ts
const API_BASE_URL = 'http://localhost:8080/api/v1';

interface ApiResponse<T> {
  success: boolean;
  data?: T;
  error?: {
    type: string;
    message: string;
    field?: string;
  };
}

class ApiClient {
  private jwtToken: string | null = null;

  async request<T>(
    endpoint: string, 
    options: RequestInit = {}
  ): Promise<ApiResponse<T>> {
    const headers: HeadersInit = {
      'Content-Type': 'application/json',
      ...options.headers,
    };

    // Agregar JWT token si existe
    if (this.jwtToken) {
      headers.Authorization = `Bearer ${this.jwtToken}`;
    }

    const response = await fetch(`${API_BASE_URL}${endpoint}`, {
      ...options,
      headers,
    });

    // Extraer JWT token de la respuesta
    const newToken = response.headers.get('X-JWT-Token');
    if (newToken) {
      this.jwtToken = newToken;
    }

    return response.json();
  }

  // Métodos específicos
  async getProducts() {
    return this.request<Product[]>('/products');
  }

  async createProduct(product: CreateProductRequest) {
    return this.request<Product>('/products', {
      method: 'POST',
      body: JSON.stringify(product),
    });
  }

  async createOrder(order: CreateOrderRequest) {
    return this.request<Order>('/orders', {
      method: 'POST',
      body: JSON.stringify(order),
    });
  }
}

export const apiClient = new ApiClient();
```

### Uso en Componentes Next.js

```typescript
// components/ProductList.tsx
import { useEffect, useState } from 'react';
import { apiClient } from '../lib/api';

export default function ProductList() {
  const [products, setProducts] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function fetchProducts() {
      try {
        const response = await apiClient.getProducts();
        if (response.success) {
          setProducts(response.data);
        }
      } catch (error) {
        console.error('Error fetching products:', error);
      } finally {
        setLoading(false);
      }
    }

    fetchProducts();
  }, []);

  if (loading) return <div>Cargando productos...</div>;

  return (
    <div>
      {products.map(product => (
        <div key={product.id}>
          <h3>{product.nombre}</h3>
          <p>Precio: ${product.precio}</p>
          <p>Stock: {product.stock}</p>
        </div>
      ))}
    </div>
  );
}
```

## 📚 Documentación API

### Swagger/OpenAPI
La documentación completa de la API está disponible en:
- **URL**: http://localhost:8080/swagger/index.html
- **Formato**: OpenAPI 3.0
- **Incluye**: Todos los endpoints, modelos, ejemplos y códigos de respuesta

### Endpoints Disponibles

| Método | Endpoint | Descripción | JWT Requerido |
|--------|----------|-------------|---------------|
| GET | `/health` | Health check | ❌ |
| GET | `/hola` | Endpoint de prueba | ❌ |
| GET | `/swagger/*` | Documentación | ❌ |
| POST | `/api/v1/products` | Crear producto | ✅ |
| GET | `/api/v1/products` | Listar productos | ✅ |
| GET | `/api/v1/products/:id` | Obtener producto | ✅ |
| PUT | `/api/v1/products/:id` | Actualizar producto | ✅ |
| DELETE | `/api/v1/products/:id` | Eliminar producto | ✅ |
| GET | `/api/v1/products/search` | Buscar productos | ✅ |
| POST | `/api/v1/orders` | Crear orden | ✅ |
| GET | `/api/v1/orders` | Listar órdenes | ✅ |
| GET | `/api/v1/orders/:id` | Obtener orden | ✅ |
| DELETE | `/api/v1/orders/:id` | Eliminar orden | ✅ |
| GET | `/api/v1/orders/product/:id` | Órdenes por producto | ✅ |
| GET | `/api/v1/orders/date-range` | Órdenes por fecha | ✅ |

## 🔧 Desarrollo Local

### Sin Docker
```bash
# 1. Instalar dependencias
go mod download

# 2. Configurar MySQL local
# Crear base de datos 'paynaudb'

# 3. Configurar variables de entorno
export MYSQL_HOST=localhost
export MYSQL_USER=root
export MYSQL_PASSWORD=yourpassword
export MYSQL_DATABASE=paynaudb

# 4. Ejecutar
go run cmd/api/main.go
```

### Generar Documentación Swagger
```bash
# Instalar swag
go install github.com/swaggo/swag/cmd/swag@latest

# Generar docs
swag init -g cmd/api/main.go

# Los archivos se generan en docs/
```

## 🏗️ Estructura del Proyecto

```
paynau-backend/
├── cmd/api/                    # Punto de entrada de la aplicación
├── internal/
│   ├── domain/                 # Capa de dominio (entidades, errores, validaciones)
│   │   ├── entities/          # Entidades de negocio
│   │   ├── errors/            # Errores personalizados
│   │   ├── services/          # Interfaces de servicios
│   │   └── validation/        # Validaciones de negocio
│   ├── application/           # Capa de aplicación (casos de uso)
│   │   ├── repositories/      # Interfaces de repositorios
│   │   └── services/          # Servicios de aplicación
│   ├── infrastructure/        # Capa de infraestructura (implementaciones)
│   │   ├── jwt/              # Implementación JWT
│   │   ├── logger/           # Implementación logging
│   │   ├── repositories/     # Implementaciones GORM
│   │   └── container/        # Inyección de dependencias
│   └── interfaces/           # Capa de interfaces (HTTP)
│       └── http/             # Controladores, middleware, rutas
├── docs/                     # Documentación Swagger generada
├── docker-compose.yml        # Configuración Docker
├── Dockerfile               # Imagen Docker de la API
└── README.md               # Este archivo
```

## 🚀 Despliegue en Producción

### Variables de Entorno Recomendadas
```env
# Producción
ENVIRONMENT=production
LOG_LEVEL=info
JWT_SECRET=your-super-secure-secret-key-256-bits-minimum
JWT_DURATION_MINUTES=60

# Base de datos
MYSQL_HOST=your-db-host
MYSQL_USER=your-db-user
MYSQL_PASSWORD=your-secure-password
MYSQL_DATABASE=paynaudb

# CORS (agregar tu dominio)
CORS_ORIGINS=https://your-frontend-domain.com,https://www.your-domain.com
```

### Docker en Producción
```bash
# Build para producción
docker build -t paynau-backend:latest .

# Run con variables de entorno
docker run -d \
  --name paynau-api \
  -p 8080:8080 \
  --env-file .env.production \
  paynau-backend:latest
```

## 🤝 Contribución

1. Fork el proyecto
2. Crear rama feature (`git checkout -b feature/nueva-funcionalidad`)
3. Commit cambios (`git commit -am 'Agregar nueva funcionalidad'`)
4. Push a la rama (`git push origin feature/nueva-funcionalidad`)
5. Crear Pull Request

## 📄 Licencia

Este proyecto está bajo la Licencia MIT. Ver `LICENSE` para más detalles.

## 📞 Soporte

Para soporte técnico o preguntas:
- **Email**: support@paynau.com
- **Documentación**: http://localhost:8080/swagger/index.html
- **Issues**: GitHub Issues del repositorio

---

**¡La API está lista para conectar con tu frontend Next.js! 🚀**
