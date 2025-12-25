/*Responsable de inicializar el servidor y de recibir las rutas*/
package main

import (
	"log"

	"github.com/DopoDev/fiber_golang/routes"
	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	app.Use(logginMiddelware)

	routes.SetupRoutes(app)

	log.Fatal(app.Listen(":8080"))
}

func logginMiddelware(c *fiber.Ctx) error {
	log.Printf("Solicitud recibida: %s %s \n body: %s\n Params: %v", c.Method(), c.Path(), c.Body(), c.AllParams())
	return c.Next()
}
