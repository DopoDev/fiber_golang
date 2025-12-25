package controller

import "github.com/gofiber/fiber/v2"

type Usuario struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func HandlerInicio(c *fiber.Ctx) error {
	return c.SendString("Hola mundo desde el servidor de Fiber")
}

func HandlerAbout(c *fiber.Ctx) error {
	return c.SendString("Página de información sobre la aplicación")
}

func HandlerContact(c *fiber.Ctx) error {
	return c.SendString("Página de contacto para la aplicación")
}

func HandlerSaludoPersonalizado(c *fiber.Ctx) error {
	//Capturamos el parametro del nombre con el contexto params
	nombre := c.Params("nombre")
	return c.SendString("!Hola, " + nombre + "¡")
}

func HandleCreacionUsuario(c *fiber.Ctx) error {
	var usuario Usuario

	if err := c.BodyParser(&usuario); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Error en el cuerpo de la solicitud",
			"message": err.Error(),
		})
	}

	return c.JSON(usuario)
}
