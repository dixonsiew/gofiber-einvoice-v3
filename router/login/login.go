package login

import (
    "einvoice/controller/login"
    "github.com/gofiber/fiber/v2"
)

func SetupRoutes(router fiber.Router) {
    inv := router.Group("/login")
    inv.Get("/token", login.LoginApi)
    inv.Get("/:tin/token", login.LoginIntApi)
}
