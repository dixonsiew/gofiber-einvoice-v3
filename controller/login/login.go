package login

import (
    "context"
    "einvoice/utils"
    "encoding/json"
    "fmt"
    "time"

    "github.com/gofiber/fiber/v2"
)

// LoginApi
//
// @Tags Login
// @Produce json
// @Success 200
// @Router /login/token [get]
func LoginApi(c *fiber.Ctx) error {
    url := fmt.Sprintf("https://%s/connect/token", utils.Setting.API_BASE_URL)
    prm := map[string]string{
        "client_id":     utils.Setting.CLIENT_ID,
        "client_secret": utils.Setting.CLIENT_SECRET,
        "grant_type":    "client_credentials",
        "scope":         "InvoicingAPI",
    }
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    res, err := utils.GetR().SetContext(ctx).SetFormData(prm).Post(url)
    statusCode := res.StatusCode()

    if err != nil {
        fmt.Println("---LoginApi---")
        fmt.Println(err)
        return c.Status(statusCode).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    var mx fiber.Map
    err = json.Unmarshal(res.Body(), &mx)
    if err != nil {
        s := res.String()
        fmt.Println("---LoginApi---")
        return c.Status(statusCode).JSON(fiber.Map{
            "err": err.Error(),
            "body": s,
        })
    }

    if statusCode != fiber.StatusOK {
        return c.Status(statusCode).JSON(mx)
    }

    if mx["access_token"] != nil {
        utils.SetToken(mx["access_token"].(string))
    }

    return c.JSON(mx)
}

// LoginIntApi
//
// @Tags Login
// @Produce json
// @Param tin path string true "This should be either the Tax Identification Number (TIN) of the taxpayer the intermediary"
// @Success 200
// @Router /login/{tin}/token [get]
func LoginIntApi(c *fiber.Ctx) error {
    tin := c.Params("tin")
    url := fmt.Sprintf("https://%s/connect/token", utils.Setting.API_BASE_URL)
    prm := map[string]string{
        "client_id":     utils.Setting.CLIENT_ID,
        "client_secret": utils.Setting.CLIENT_SECRET,
        "grant_type":    "client_credentials",
        "scope":         "InvoicingAPI",
    }
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetHeader("onbehalfof", tin).
        SetFormData(prm).
        Post(url)
    statusCode := res.StatusCode()

    if err != nil {
        fmt.Println("---LoginIntApi---")
        fmt.Println(err)
        return c.Status(statusCode).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    var mx fiber.Map
    err = json.Unmarshal(res.Body(), &mx)
    if err != nil {
        s := res.String()
        fmt.Println("---LoginIntApi---")
        return c.Status(statusCode).JSON(fiber.Map{
            "err": err.Error(),
            "body": s,
        })
    }

    if statusCode != fiber.StatusOK {
        return c.Status(statusCode).JSON(mx)
    }

    if mx["access_token"] != nil {
        utils.SetIntToken(mx["access_token"].(string), tin)
    }

    return c.JSON(mx)
}
