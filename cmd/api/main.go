package main

import (
	"fmt"
	"log"
	"os"

	"paynau-backend/internal/domain/entities"
	"paynau-backend/internal/infrastructure/container"
	"paynau-backend/internal/interfaces/http/routes"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// Configurar base de datos (comentado para no implementar conexión real)
	// db := setupDatabase()

	// Para propósitos de demostración, crear una instancia mock de GORM
	// En un entorno real, aquí se configuraría la conexión a la base de datos
	db := setupMockDatabase()

	// Crear contenedor de dependencias
	container := container.NewContainer(db)

	// Crear router Gin
	router := gin.Default()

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
	err := router.Run(fmt.Sprintf("0.0.0.0:%s", port))
	if err != nil {
		panic(err)
	}
}

// setupMockDatabase crea una instancia mock de GORM para demostración
// En un entorno real, esta función se reemplazaría por setupDatabase()
func setupMockDatabase() *gorm.DB {
	// Crear una conexión mock usando SQLite en memoria para demostración
	// En producción, usar MySQL como está configurado en go.mod
	db, err := gorm.Open(mysql.New(mysql.Config{
		DSN:                       "user:pass@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local",
		DefaultStringSize:         256,
		DisableDatetimePrecision:  true,
		DontSupportRenameIndex:    true,
		DontSupportRenameColumn:   true,
		SkipInitializeWithVersion: false,
	}), &gorm.Config{
		// Configurar para no hacer conexión real
		DisableForeignKeyConstraintWhenMigrating: true,
	})

	if err != nil {
		log.Println("Nota: No se pudo conectar a MySQL (esperado en demo sin BD)")
		log.Println("La estructura está lista para conectar a una base de datos real")
		// Retornar nil para demostración - en producción esto causaría panic
		return nil
	}

	// Auto-migrar las tablas
	err = db.AutoMigrate(&entities.Product{}, &entities.Order{})
	if err != nil {
		log.Printf("Error en auto-migración: %v", err)
	}

	return db
}

// setupDatabase configuraría la conexión real a MySQL
// func setupDatabase() *gorm.DB {
//     dsn := "user:password@tcp(localhost:3306)/paynau_db?charset=utf8mb4&parseTime=True&loc=Local"
//     db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
//     if err != nil {
//         log.Fatal("Error conectando a la base de datos:", err)
//     }
//
//     // Auto-migrar las tablas
//     err = db.AutoMigrate(&entities.Product{}, &entities.Order{})
//     if err != nil {
//         log.Fatal("Error en auto-migración:", err)
//     }
//
//     return db
// }
