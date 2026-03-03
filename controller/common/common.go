package common

import (
    "context"
    "einvoice/cron"
    "einvoice/utils"
    "encoding/json"
    "fmt"
    "time"

    "github.com/gofiber/fiber/v2"
)

// GetTaxPayerTin
//
// @Tags Common
// @Produce json
// @Param idType query string true  "idType" default(NRIC)
// @Param idValue query string true "idValue"
// @Success 200
// @Router /common/taxpayer/search/tin [get]
func GetTaxPayerTin(c *fiber.Ctx) error {
    authHeader, statusCode, err := utils.GetAuthHeader("")
    if statusCode != fiber.StatusOK {
        return c.Status(statusCode).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    url := fmt.Sprintf("https://%s/api/v1.0/taxpayer/search/tin", utils.Setting.API_BASE_URL)
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetHeader(fiber.HeaderAuthorization, authHeader).
        SetQueryParam("idType", c.Query("idType")).
        SetQueryParam("idValue", c.Query("idValue")).
        Get(url)
    statusCode = res.StatusCode()

    if err != nil {
        return c.Status(statusCode).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    var md fiber.Map
    err = json.Unmarshal(res.Body(), &md)
    if err != nil {
        s := res.String()
        return c.Status(statusCode).JSON(fiber.Map{
            "err":  err.Error(),
            "body": s,
        })
    }

    if statusCode != fiber.StatusOK {
        return c.Status(statusCode).JSON(md)
    }

    return c.Status(statusCode).JSON(md)
}

// StartCron
//
// @Tags Common
// @Produce json
// @Success 200
// @Router /common/cron/start [get]
func StartCron(c *fiber.Ctx) error {
    cron.StartCronSubmit()
    return c.JSON(fiber.Map{
        "status": cron.CronStatus,
    })
}

// StopCron
//
// @Tags Common
// @Produce json
// @Success 200
// @Router /common/cron/stop [get]
func StopCron(c *fiber.Ctx) error {
    cron.StopCronSubmit()
    return c.JSON(fiber.Map{
        "status": cron.CronStatus,
    })
}

// CronStat
//
// @Tags Common
// @Produce json
// @Success 200
// @Router /common/cron/stat [get]
func CronStat(c *fiber.Ctx) error {
    return c.JSON(fiber.Map{
        "status": cron.CronStatus,
    })
}

// TestCert
//
// @Tags Common
// @Produce json
// @Success 200
// @Router /common/testcert [get]
func TestCert(c *fiber.Ctx) error {
    s, b := utils.TestCert()
    return c.JSON(fiber.Map{
        "txt":     s,
        "success": b,
    })
}
