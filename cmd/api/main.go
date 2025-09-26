// @title PayNau Backend API
// @version 1.0
// @description API REST para gestión de productos y órdenes con Clean Architecture
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /
// @schemes http https

package main

import (
	"fmt"
	"log"
	"os"

	"paynau-backend/internal/domain/entities"
	"paynau-backend/internal/infrastructure/container"
	"paynau-backend/internal/interfaces/http/routes"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	_ "paynau-backend/docs" // Importar documentación generada por swag
)

func main() {
	// Cargar variables de entorno
	if err := godotenv.Load(); err != nil {
		log.Println("No se encontró archivo .env, usando variables de entorno del sistema")
	}

	// Configurar base de datos
	db := setupDatabase()

	// Crear contenedor de dependencias
	container, err := container.NewContainer(db)
	if err != nil {
		log.Fatal("Error creando contenedor de dependencias:", err)
	}

	// Crear router Gin
	router := gin.Default()

	// Configurar CORS para frontend (Next.js)
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:3001", "https://your-frontend-domain.com"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-JWT-Token"},
		ExposeHeaders:    []string{"X-JWT-Token"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Configurar middleware global
	router.Use(container.JWTMiddleware.LoggingMiddleware())
	router.Use(container.JWTMiddleware.RequireJWT())

	// Configurar Swagger
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Configurar rutas
	routes.SetupRoutes(router, container.ProductHandler, container.OrderHandler)

	// Endpoint de ejemplo (mantener compatibilidad)
	router.GET("/hola", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store") // evitar cache en navegador
		c.JSON(200, gin.H{
			"message": "hola!!!",
		})
	})

	// Leer puerto desde variable de entorno HOST_PORT, si no existe usar 8080 por defecto
	port := os.Getenv("HOST_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Servidor iniciando en puerto %s", port)
	log.Println("Endpoints disponibles:")
	log.Println("  GET    /health")
	log.Println("  GET    /hola")
	log.Println("  GET    /swagger/index.html - Documentación Swagger")
	log.Println("  POST   /api/v1/products")
	log.Println("  GET    /api/v1/products")
	log.Println("  GET    /api/v1/products/:id")
	log.Println("  PUT    /api/v1/products/:id")
	log.Println("  DELETE /api/v1/products/:id")
	log.Println("  GET    /api/v1/products/search?name=...")
	log.Println("  POST   /api/v1/orders")
	log.Println("  GET    /api/v1/orders")
	log.Println("  GET    /api/v1/orders/:id")
	log.Println("  PUT    /api/v1/orders/:id")
	log.Println("  DELETE /api/v1/orders/:id")
	log.Println("  GET    /api/v1/orders/product/:productId")
	log.Println("  GET    /api/v1/orders/date-range?start_date=...&end_date=...")

	// Ejecutar servidor en 0.0.0.0:PORT
	err = router.Run(fmt.Sprintf("0.0.0.0:%s", port))
	if err != nil {
		panic(err)
	}
}

// setupDatabase configura la conexión a MySQL usando variables de entorno
func setupDatabase() *gorm.DB {
	// Obtener configuración de base de datos desde variables de entorno
	user := os.Getenv("MYSQL_USER")
	password := os.Getenv("MYSQL_PASSWORD")
	host := os.Getenv("MYSQL_HOST")
	port := os.Getenv("MYSQL_PORT")
	database := os.Getenv("MYSQL_DATABASE")
	charset := os.Getenv("MYSQL_CHARSET")
	parseTime := os.Getenv("MYSQL_PARSETIME")
	loc := os.Getenv("MYSQL_LOC")

	// Valores por defecto si no están definidas las variables
	if user == "" {
		user = "paynauuser"
	}
	if password == "" {
		password = "asdf"
	}
	if host == "" {
		host = "localhost"
	}
	if port == "" {
		port = "3306"
	}
	if database == "" {
		database = "paynaudb"
	}
	if charset == "" {
		charset = "utf8mb4"
	}
	if parseTime == "" {
		parseTime = "True"
	}
	if loc == "" {
		loc = "Local"
	}

	// Construir DSN
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=%s&loc=%s",
		user, password, host, port, database, charset, parseTime, loc)

	log.Printf("Conectando a base de datos: %s@%s:%s/%s", user, host, port, database)

	// Conectar a la base de datos
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Error conectando a la base de datos:", err)
	}

	log.Println("Conexión a base de datos establecida exitosamente")

	// Auto-migrar las tablas
	log.Println("Ejecutando migraciones...")
	err = db.AutoMigrate(&entities.Product{}, &entities.Order{})
	if err != nil {
		log.Fatal("Error en auto-migración:", err)
	}

	log.Println("Migraciones completadas exitosamente")
	return db
}
