/* Define las rutas del servidor */
package routes

import (
	"github.com/DopoDev/fiber_golang/controller"
	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	//Creación de ruta temporal
	app.Get("/", controller.HandlerInicio)

	//Ruta estatica para por ejemplo una página de about
	app.Get("/about", controller.HandlerAbout)

	app.Get("/contact", controller.HandlerContact)

	//Saludo personalizado con request param
	app.Get("/saludo/:nombre", controller.HandlerSaludoPersonalizado)

	//Envia datos y los retorna como confirmación de que fue procesada la solicitud
	app.Post("/api/usuarios", controller.HandleCreacionUsuario)
}
