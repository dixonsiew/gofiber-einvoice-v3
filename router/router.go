package router

import (
    "einvoice/router/common"
    "einvoice/router/document"
    "einvoice/router/invoice"
    "einvoice/router/login"
    "fmt"

    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/logger"
)

func SetupRoutes(app *fiber.App, basePath string) {
    api := app.Group(fmt.Sprintf("/%s", basePath), logger.New())
    common.SetupRoutes(api)
    document.SetupRoutes(api)
    login.SetupRoutes(api)
    invoice.SetupRoutes(api)
}
