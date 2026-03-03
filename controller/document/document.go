package document

import (
    "context"
    "einvoice/model"
    "einvoice/utils"
    "encoding/json"
    "fmt"
    "time"

    srv "einvoice/service"

    "github.com/gofiber/fiber/v2"
)

// PutCancelDocument
//
// @Tags Documents
// @Param uuid path string true "Unique ID of existing document"
// @Param payload body model.CancelDocDto true "CancelDocDto payload"
// @Accept json
// @Produce json
// @Success 200
// @Router /documents/{uuid}/cancel [put]
func PutCancelDocument(c *fiber.Ctx) error {
    o := new(model.CancelDocDto)

    if err := c.BodyParser(o); err != nil {
        return err
    }

    err := utils.ValidatePayload(o, c)
    if err != nil {
        return err
    }

    mx := fiber.Map{
        "status": "cancelled",
        "reason": o.Reason,
    }

    uuid := c.Params("uuid")
    tin, err := srv.GetInvoiceEventOnBehalfByUUID(uuid)
    if err != nil {
        utils.LogError(err)
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    authHeader, statusCode, err := utils.GetAuthHeader(tin)
    if statusCode != fiber.StatusOK {
        return c.Status(statusCode).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    url := fmt.Sprintf("https://%s/api/v1.0/documents/state/%s/state", utils.Setting.API_BASE_URL, uuid)
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetHeader(fiber.HeaderAuthorization, authHeader).
        SetHeader(fiber.HeaderContentType, fiber.MIMEApplicationJSON).
        SetBody(mx).
        Put(url)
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

// PutRejectDocument
//
// @Tags Documents
// @Param uuid path string true "Unique ID of existing document"
// @Param payload body model.CancelDocDto true "CancelDocDto payload"
// @Accept json
// @Produce json
// @Success 200
// @Router /documents/{uuid}/reject [put]
func PutRejectDocument(c *fiber.Ctx) error {
    o := new(model.CancelDocDto)

    if err := c.BodyParser(o); err != nil {
        return err
    }

    err := utils.ValidatePayload(o, c)
    if err != nil {
        return err
    }

    mx := fiber.Map{
        "status": "Rejected",
        "reason": o.Reason,
    }

    uuid := c.Params("uuid")
    tin, err := srv.GetInvoiceEventOnBehalfByUUID(uuid)
    if err != nil {
        utils.LogError(err)
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    authHeader, statusCode, err := utils.GetAuthHeader(tin)
    if statusCode != fiber.StatusOK {
        return c.Status(statusCode).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    url := fmt.Sprintf("https://%s/api/v1.0/documents/state/%s/state", utils.Setting.API_BASE_URL, uuid)
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetHeader(fiber.HeaderAuthorization, authHeader).
        SetHeader(fiber.HeaderContentType, fiber.MIMEApplicationJSON).
        SetBody(mx).
        Put(url)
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

// GetRecentDocuments
//
// @Tags Documents
// @Produce json
// @Param pageNo query string true  "pageNo" default(1)
// @Param pageSize query string true "pageSize" default(20)
// @Param onbehalfof query string false "onbehalfof"
// @Success 200
// @Router /documents/recent [get]
func GetRecentDocuments(c *fiber.Ctx) error {
    tin := c.Query("onbehalfof")
    authHeader, statusCode, err := utils.GetAuthHeader(tin)
    if statusCode != fiber.StatusOK {
        return c.Status(statusCode).JSON(fiber.Map{
            "err": err,
        })
    }

    url := fmt.Sprintf("https://%s/api/v1.0/documents/recent", utils.Setting.API_BASE_URL)
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetHeader(fiber.HeaderAuthorization, authHeader).
        SetQueryParam("pageNo", c.Query("pageNo")).
        SetQueryParam("pageSize", c.Query("pageSize")).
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

// GetSubmissions
//
// @Tags Documents
// @Produce json
// @Param submissionUid path string true "Unique ID of the document submission to retrieve"
// @Param pageNo query string true  "pageNo" default(1)
// @Param pageSize query string true "pageSize" default(20)
// @Param onbehalfof query string false "onbehalfof"
// @Success 200
// @Router /documents/documentsubmissions/{submissionUid} [get]
func GetSubmissions(c *fiber.Ctx) error {
    tin := c.Query("onbehalfof")
    authHeader, statusCode, err := utils.GetAuthHeader(tin)
    if statusCode != fiber.StatusOK {
        return c.Status(statusCode).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    submissionUid := c.Params("submissionUid")
    url := fmt.Sprintf("https://%s/api/v1.0/documentsubmissions/%s", utils.Setting.API_BASE_URL, submissionUid)
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetHeader(fiber.HeaderAuthorization, authHeader).
        SetQueryParam("pageNo", c.Query("pageNo")).
        SetQueryParam("pageSize", c.Query("pageSize")).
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

// GetDocumentsDetails
//
// @Tags Documents
// @Produce json
// @Param uuid path string true "Unique ID of the document to retrieve"
// @Success 200
// @Router /documents/{uuid}/details [get]
func GetDocumentsDetails(c *fiber.Ctx) error {
    uuid := c.Params("uuid")
    tin, err := srv.GetInvoiceEventOnBehalfByUUID(uuid)
    if err != nil {
        utils.LogError(err)
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    authHeader, statusCode, err := utils.GetAuthHeader(tin)
    if statusCode != fiber.StatusOK {
        return c.Status(statusCode).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    url := fmt.Sprintf("https://%s/api/v1.0/documents/%s/details", utils.Setting.API_BASE_URL, uuid)
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetHeader(fiber.HeaderAuthorization, authHeader).
        Get(url)
    statusCode = res.StatusCode()

    if err != nil {
        return c.Status(statusCode).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    if statusCode == fiber.StatusUnauthorized && tin == "" {
        istatus := utils.Relogin()
        if istatus == fiber.StatusOK {
            authHeader, statusCode, err = utils.GetAuthHeader(tin)
            res, err = utils.GetR().
                SetHeader(fiber.HeaderAuthorization, authHeader).
                Get(url)
            statusCode = res.StatusCode()

            if err != nil {
                return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
                    "err": err.Error(),
                })
            }
        }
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

// GetDocumentsRaw
//
// @Tags Documents
// @Produce json
// @Param        uuid   path      string  true  "Unique ID of the document to retrieve"
// @Success 200
// @Router /documents/{uuid}/raw [get]
func GetDocumentsRaw(c *fiber.Ctx) error {
    uuid := c.Params("uuid")
    tin, err := srv.GetInvoiceEventOnBehalfByUUID(uuid)
    if err != nil {
        utils.LogError(err)
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    authHeader, statusCode, err := utils.GetAuthHeader(tin)
    if statusCode != fiber.StatusOK {
        return c.Status(statusCode).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    url := fmt.Sprintf("https://%s/api/v1.0/documents/%s/raw", utils.Setting.API_BASE_URL, uuid)
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetHeader(fiber.HeaderAuthorization, authHeader).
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

// GetDocumentXml
//
// @Tags Documents
// @Produce json
// @Param        uuid   path      string  true  "Unique ID of the document to retrieve"
// @Success 200
// @Router /documents/{uuid}/xml [get]
func GetDocumentXml(c *fiber.Ctx) error {
    port := utils.Setting.PORT
    uuid := c.Params("uuid")
    url := fmt.Sprintf("http://localhost:%s/einvoice/documents/%s/raw", port, uuid)
    ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
    defer cancel()
    res, err := utils.GetR().SetContext(ctx).Get(url)
    statusCode := res.StatusCode()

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

    if md["document"] != nil {
        x := md["document"].(string)
        // x = strings.ReplaceAll(x, "\r\n", "")
        c.Set(fiber.HeaderContentType, fiber.MIMETextXML)
        return c.Status(statusCode).SendString(x)
    }

    return c.Status(statusCode).JSON(md)
}
