package common

import (
    "einvoice/controller/common"
    "github.com/gofiber/fiber/v2"
)

func SetupRoutes(router fiber.Router) {
    inv := router.Group("/common")
    inv.Get("/taxpayer/search/tin", common.GetTaxPayerTin)
    inv.Get("/cron/start", common.StartCron)
    inv.Get("/cron/stop", common.StopCron)
    inv.Get("/cron/stat", common.CronStat)
    inv.Get("/testcert", common.TestCert)
}
