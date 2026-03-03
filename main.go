package main

import (
    "chilkat"
    "einvoice/cron"
    "einvoice/database"
    _ "einvoice/docs"
    "einvoice/router"
    "einvoice/utils"
    "errors"
    "fmt"
    "html/template"
    "os"

    "github.com/gofiber/contrib/fiberzerolog"
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/compress"
    "github.com/gofiber/fiber/v2/middleware/recover"
    "github.com/gofiber/swagger"
    redoc "github.com/natebwangsut/fiber-redoc"
)

// @title Swagger E-Invoice API
// @version 1.0
// @description This is a e-invoice server.
// @BasePath /einvoice
func main() {
    glob := chilkat.NewGlobal()
    success := glob.UnlockBundle("NVAMSC.CB1052027_ufS2eFwCov1U")
    if success != true {
        fmt.Println(glob.LastErrorText())
        utils.Logger.Fatal().Msg(glob.LastErrorText())
    }

    glob.DisposeGlobal()

    utils.MakeIntToken()

    utils.SetValidator()
    utils.SetSetting()
    runLogFile, _ := os.OpenFile(
        "app.log",
        os.O_APPEND|os.O_CREATE|os.O_WRONLY,
        0664,
    )
    defer runLogFile.Close()
    utils.SetLogger(runLogFile)
    port := utils.Setting.PORT
    cron.CronStatus = "STOP"

    if !fiber.IsChild() {
        cron.SetupCron(port)
        defer cron.ShutdownCron()
    }

    app := fiber.New(fiber.Config{
        Prefork: false,
        ErrorHandler: func(c *fiber.Ctx, err error) error {
            code := fiber.StatusInternalServerError
            var e *fiber.Error
            if errors.As(err, &e) {
                code = e.Code
            }

            return c.Status(code).JSON(fiber.Map{
                "err": err.Error(),
            })
        },
    })
    app.Use(recover.New())
    app.Use(compress.New())
    // app.Use("/app", cors.Config{AllowOrigins: "*"})
    app.Use(fiberzerolog.New(fiberzerolog.Config{
        Logger: &utils.Logger,
    }))
    database.ConnectDB()
    defer database.GetDb().Close()

    basePath := "einvoice"
    initSwagger(app, basePath)
    router.SetupRoutes(app, basePath)

    go cron.GetToken()

    err := app.Listen(fmt.Sprintf(":%s", port))

    if err != nil {
        utils.Logger.Fatal().Err(err).Msg("Fiber app error")
    }
}

func initSwagger(app *fiber.App, basePath string) {
    b, _ := os.ReadFile("./public/css/theme-flattop.css")
    css := string(b)

    cfg := swagger.Config{
        URL:          "doc.json",
        DeepLinking:  true,
        DocExpansion: "list",
        Title:        "Swagger E-Invoice API",
        SyntaxHighlight: &swagger.SyntaxHighlightConfig{
            Activate: true,
            Theme:    "arta",
        },
        CustomStyle: template.CSS(css),
    }

    app.Get(fmt.Sprintf("/%s/docs/*", basePath), swagger.New(cfg))
    app.Get(fmt.Sprintf("/%s/redocs/*", basePath), redoc.Handler)

    app.Static(fmt.Sprintf("/%s/static", basePath), "./public")
}
