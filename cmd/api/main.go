package main

import (
	"fmt"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// Crear router Gin
	router := gin.Default()

	// Endpoint de ejemplo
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

	// Ejecutar servidor en 0.0.0.0:PORT
	err := router.Run(fmt.Sprintf("0.0.0.0:%s", port))
	if err != nil {
		panic(err)
	}
}
