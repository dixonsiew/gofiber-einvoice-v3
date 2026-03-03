package invoice

import (
    "context"
    "einvoice/dbmodel"
    "einvoice/model"
    srv "einvoice/service"
    "einvoice/utils"
    "encoding/json"
    "fmt"
    "strings"
    "time"

    "github.com/flosch/pongo2/v6"
    "github.com/gofiber/fiber/v2"
)

// GetInvoiceXml
//
// @Tags Invoice
// @Produce xml
// @Param        seqno   path      string  true  "Event Seq No of the event to retrieve"
// @Success 200
// @Router /invoice/xml/{seqno} [get]
func GetInvoiceXml(c *fiber.Ctx) error {
    docver := utils.Setting.DOC_VER
    seqno := c.Params("seqno")
    st, _ := srv.GetInvoiceSetting()
    o, _ := srv.GetInvoiceEventBySeqNo(seqno)
    var (
        buyer    dbmodel.INTF_INT_EINVOICE_BUYER
        supp     dbmodel.INTF_INT_EINVOICE_SUPPLIER
        invCodes []string
    )

    if o.EVENT_SEQ_NO != "" {
        id := o.EVENT_SEQ_NO
        buyer, _ = srv.GetInvoiceBuyer(id)
        supp, _ = srv.GetInvoiceSupplier(id)
        invCodes, _ = srv.GetSubmissionInvCodes(id)
    } else {
        return c.Status(fiber.StatusNoContent).SendString("")
    }

    /* schemes := []string{"NRIC", "BRN", "ARMY"}

       if slices.Contains(schemes, buyer.BUYER_REG_SCHEME_ID) {
           tin := srv.GetTin(buyer.BUYER_REG_ID)
           if tin == "" {
               tin = utils.GetBuyerTin(buyer.BUYER_REG_ID, buyer.BUYER_REG_SCHEME_ID, c)
               if tin != "" {
                   buyer.BUYER_TIN = tin
                   srv.InsertTin(tin, buyer.BUYER_REG_ID)
               }
           } else {
               buyer.BUYER_TIN = tin
           }
       } */

    srv.GetBuyerTin(c, &buyer)

    prepaid_payment_date := ""
    prepaid_payment_time := ""
    if o.PRE_PAYMENT_DATE != "" {
        prepaid_payment_date = o.PRE_PAYMENT_DATE[:10]
        prepaid_payment_time = o.PRE_PAYMENT_DATE[11:19]
    }

    xml := utils.GetXmlType(o.EINVOICE_TYPE_CODE)
    tpl := pongo2.Must(pongo2.FromFile(xml))
    ldoc := make([]string, 0)

    for _, invCode := range invCodes {
        items, _ := srv.GetInvoiceLineItem(invCode)
        orgCode := ""
        orgCodeAdd := ""
        orgRefNo := ""
        if len(items) > 0 {
            it := items[0]
            orgCode = it.EINVOICE_ORG_CODE
            orgCodeAdd = it.EINVOICE_ORG_CODE_ADD
            orgRefNo = it.EINVOICE_ORG_REF_NO
        }
        s, _ := tpl.Execute(pongo2.Context{
            "doc_ver":              docver,
            "inv_code":             invCode,
            "issue_date":           o.EINVOICE_DATE[:10],
            "issue_time":           o.EINVOICE_DATE[11:19],
            "billing_date":         o.BILLING_DATE[:10],
            "prepaid_payment_date": prepaid_payment_date,
            "prepaid_payment_time": prepaid_payment_time,
            "setting":              st,
            "event":                o,
            "buyer":                buyer,
            "supp":                 supp,
            "items":                items,
            "orgCode":              orgCode,
            "orgCodeAdd":           orgCodeAdd,
            "orgRefNo":             orgRefNo,
        })
        sxml := utils.TrimXml(s)
        if docver == "1.1" {
            sxml = utils.GetSignature(s)
        }

        ldoc = append(ldoc, sxml)
    }

    c.Set(fiber.HeaderContentType, fiber.MIMETextXML)
    return c.SendString(ldoc[0])
}

// GetInvoiceSubmit
//
// @Tags Invoice
// @Produce json
// @Success 200
// @Router /invoice/submit [get]
func GetInvoiceSubmit(c *fiber.Ctx) error {
    docver := utils.Setting.DOC_VER
    st, _ := srv.GetInvoiceSetting()
    o, _ := srv.GetInvoiceEvent()
    var (
        buyer    dbmodel.INTF_INT_EINVOICE_BUYER
        supp     dbmodel.INTF_INT_EINVOICE_SUPPLIER
        invCodes []string
    )

    if o.EVENT_SEQ_NO != "" {
        id := o.EVENT_SEQ_NO
        buyer, _ = srv.GetInvoiceBuyer(id)
        supp, _ = srv.GetInvoiceSupplier(id)
        invCodes, _ = srv.GetSubmissionInvCodes(id)
    } else {
        return c.Status(fiber.StatusNoContent).SendString("")
    }

    authHeader, statusCode, err := utils.GetAuthHeader(o.ON_BEHALF_OF)
    if statusCode != fiber.StatusOK {
        srv.UpdateInvoiceEventRejected(o.EVENT_SEQ_NO, fmt.Sprintf("%d - %s", statusCode, err.Error()), nil)
        return c.Status(statusCode).JSON(fiber.Map{
            "err": err,
        })
    }

    /* schemes := []string{"NRIC", "BRN", "ARMY"}

       if slices.Contains(schemes, buyer.BUYER_REG_SCHEME_ID) {
           tin := srv.GetTin(buyer.BUYER_REG_ID)
           if tin == "" {
               tin = utils.GetBuyerTin(buyer.BUYER_REG_ID, buyer.BUYER_REG_SCHEME_ID, c)
               if tin != "" {
                   buyer.BUYER_TIN = tin
                   srv.InsertTin(tin, buyer.BUYER_REG_ID)
               }
           } else {
               buyer.BUYER_TIN = tin
           }
       } */

    srv.GetBuyerTin(c, &buyer)

    prepaid_payment_date := ""
    prepaid_payment_time := ""
    if o.PRE_PAYMENT_DATE != "" {
        prepaid_payment_date = o.PRE_PAYMENT_DATE[:10]
        prepaid_payment_time = o.PRE_PAYMENT_DATE[11:19]
    }

    xml := utils.GetXmlType(o.EINVOICE_TYPE_CODE)
    tpl := pongo2.Must(pongo2.FromFile(xml))
    ld := make([]model.Document, 0)

    for _, invCode := range invCodes {
        items, _ := srv.GetInvoiceLineItem(invCode)
        orgCode := ""
        orgCodeAdd := ""
        orgRefNo := ""
        if len(items) > 0 {
            it := items[0]
            orgCode = it.EINVOICE_ORG_CODE
            orgCodeAdd = it.EINVOICE_ORG_CODE_ADD
            orgRefNo = it.EINVOICE_ORG_REF_NO
        }
        s, _ := tpl.Execute(pongo2.Context{
            "doc_ver":              docver,
            "inv_code":             invCode,
            "issue_date":           o.EINVOICE_DATE[:10],
            "issue_time":           o.EINVOICE_DATE[11:19],
            "billing_date":         o.BILLING_DATE[:10],
            "prepaid_payment_date": prepaid_payment_date,
            "prepaid_payment_time": prepaid_payment_time,
            "setting":              st,
            "event":                o,
            "buyer":                buyer,
            "supp":                 supp,
            "items":                items,
            "orgCode":              orgCode,
            "orgCodeAdd":           orgCodeAdd,
            "orgRefNo":             orgRefNo,
        })
        data := utils.TrimXml(s)
        if docver == "1.1" {
            data = utils.GetSignature(s)
        }

        document := utils.GetBase64(data)
        documentHash := utils.GetSHA256(data)
        codeNumber := invCode
        doc := model.Document{
            Format:       "XML",
            Document:     document,
            DocumentHash: documentHash,
            CodeNumber:   codeNumber,
        }
        ld = append(ld, doc)
    }

    url := fmt.Sprintf("https://%s/api/v1.0/documentsubmissions", utils.Setting.API_BASE_URL)
    mx := fiber.Map{
        "documents": ld,
    }
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetHeader(fiber.HeaderAuthorization, authHeader).
        SetHeader(fiber.HeaderContentType, fiber.MIMEApplicationJSON).
        SetBody(mx).
        Post(url)
    statusCode = res.StatusCode()

    if err != nil {
        return c.Status(statusCode).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    if statusCode == fiber.StatusUnauthorized && o.ON_BEHALF_OF == "" {
        istatus := utils.Relogin()
        if istatus != fiber.StatusOK {
            srv.UpdateInvoiceEventRejected(o.EVENT_SEQ_NO, fmt.Sprintf("%d", istatus), nil)
            return c.Status(istatus).JSON(fiber.Map{
                "status": istatus,
            })
        } else {
            authHeader, statusCode, err = utils.GetAuthHeader(o.ON_BEHALF_OF)
            res, err = utils.GetR().
                SetContext(ctx).
                SetHeader(fiber.HeaderAuthorization, authHeader).
                SetHeader(fiber.HeaderContentType, fiber.MIMEApplicationJSON).
                SetBody(mx).
                Post(url)
            statusCode = res.StatusCode()

            if err != nil {
                return c.Status(statusCode).JSON(fiber.Map{
                    "err": err.Error(),
                })
            }
        }
    }

    if statusCode == fiber.StatusForbidden {
        srv.UpdateInvoiceEventRejected(o.EVENT_SEQ_NO, fmt.Sprintf("%d - IncorrectSubmitter", statusCode), nil)
        return c.Status(statusCode).JSON(fiber.Map{
            "status": statusCode,
        })
    }

    if statusCode == fiber.StatusRequestEntityTooLarge {
        ex := "Request entity too large"
        srv.UpdateInvoiceEventRejected(o.EVENT_SEQ_NO, fmt.Sprintf("%d - %s", statusCode, ex), nil)
        return c.Status(statusCode).JSON(fiber.Map{
            "err": "Request entity too large",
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

    if statusCode != fiber.StatusAccepted {
        if statusCode == fiber.StatusUnprocessableEntity {
            if md["error"] != nil {
                ex := md["error"].(string)
                srv.UpdateInvoiceEventRejected(o.EVENT_SEQ_NO, fmt.Sprintf("%d - %s", statusCode, ex), nil)
            }
        } else {
            if md["error"] != nil {
                merr := md["error"].(map[string]any)
                errms := ""
                if merr["details"] != nil {
                    errdetls := merr["details"].([]any)
                    if errdetls != nil {
                        ls := make([]string, 0)
                        for j := range errdetls {
                            errdet := errdetls[j].(map[string]any)
                            s := errdet["message"].(string)
                            ls = append(ls, s)
                        }

                        errms = strings.Join(ls, "|")
                        srv.UpdateInvoiceEventRejected(o.EVENT_SEQ_NO, fmt.Sprintf("%d - %s", statusCode, errms), nil)
                    }
                }
            } else {
                if statusCode != fiber.StatusUnauthorized {
                    srv.UpdateInvoiceEventRejected(o.EVENT_SEQ_NO, fmt.Sprintf("%d", statusCode), nil)
                }
            }
        }

        return c.Status(statusCode).JSON(md)
    }

    if md["submissionUid"] != nil {
        // submissionUid := md["submissionUid"].(string)
        srv.InvoiceSubmitted(o.EVENT_SEQ_NO, o.EINVOICE_CODE, statusCode, md)
    } else {
        srv.InvoiceRejected(o.EVENT_SEQ_NO, o.EINVOICE_CODE, statusCode, md)
    }

    return c.Status(statusCode).JSON(md)
}

// GetInvoiceSubmittedDoc
//
// @Tags Invoice
// @Produce json
// @Success 200
// @Router /invoice/submit/doc [get]
func GetInvoiceSubmittedDoc(c *fiber.Ctx) error {
    docver := utils.Setting.DOC_VER
    o, _ := srv.GetInvoiceSubmittedDoc()
    if o.DOCUMENT_UUID == "" {
        return c.Status(fiber.StatusNoContent).SendString("")
    }

    status, md := utils.GetDocumentStatus(o.DOCUMENT_UUID)
    time.Sleep(200 * time.Millisecond)
    if md == nil {
        return c.Status(fiber.StatusNoContent).SendString("")
    }

    if status == "Submitted" {
        srv.UpdateInvoiceSubmittedDocProcessDateTime(o.DOCUMENT_UUID)
    }

    if status != "Submitted" {
        srv.SubmittedDocDetail(o.DOCUMENT_UUID, md, docver)
    }

    return c.Status(fiber.StatusOK).JSON(md)
}

// GetInvoiceEvent
//
// @Tags Invoice
// @Produce json
// @Success 200 {object} model.EventRp
// @Router /invoice/events [get]
func GetInvoiceEvent(c *fiber.Ctx) error {
    st, _ := srv.GetInvoiceSetting()
    o, _ := srv.GetInvoiceEvent()
    if o.EVENT_SEQ_NO != "" {
        id := o.EVENT_SEQ_NO
        buyer, _ := srv.GetInvoiceBuyer(id)
        supp, _ := srv.GetInvoiceSupplier(id)
        items, _ := srv.GetInvoiceLineItem(id)
        x := model.EventRp{
            Setting: st,
            Event:   o,
            Buyer:   buyer,
            Supp:    supp,
            Items:   items,
        }
        return c.JSON(x)
    }

    return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
        "error": "notFound",
    })
}

// UpdateInvoiceSubmittedDocQr
//
// @Tags Invoice
// @Produce json
// @Param        uuid   path      string  true  "Document UUID"
// @Param        longid path      string  true  "Document LongId"
// @Success 200
// @Router /invoice/submit/doc/qr/{uuid}/{longid} [put]
func UpdateInvoiceSubmittedDocQr(c *fiber.Ctx) error {
    uuid := c.Params("uuid")
    longId := c.Params("longid")
    data, err := utils.GetQrBase64(uuid, longId)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "err": err,
        })
    }

    srv.UpdateInvoiceSubmittedDocQr(uuid, data, nil)
    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "status": "ok",
    })
}

// GetInvoiceSubmittedDocQr
//
// @Tags Invoice
// @Produce json
// @Param        uuid   path      string  true  "Document UUID"
// @Success 200
// @Router /invoice/submit/doc/qr/{uuid} [get]
func GetInvoiceSubmittedDocQr(c *fiber.Ctx) error {
    uuid := c.Params("uuid")
    data, err := srv.GetInvoiceSubmittedDocQr(uuid)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "err": err,
        })
    } else {
        if data == nil {
            return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
                "error": "notFound",
            })
        }
    }

    c.Set(fiber.HeaderContentType, "image/png")
    return c.Send(data)
}

// GetInvoice72
//
// @Tags Invoice
// @Produce json
// @Success 200
// @Router /invoice/72hr [get]
func GetInvoiceCsv72(c *fiber.Ctx) error {
    go func() {
        srv.UpdateInvoiceSubmittedDocSuspended()
    }()
    return c.JSON(fiber.Map{
        "status": fiber.StatusOK,
    })
}

// GetInvoicePending
//
// @Tags Invoice
// @Produce json
// @Success 200
// @Router /invoice/pending [get]
func GetInvoicePending(c *fiber.Ctx) error {
    o, err := srv.GetInvoicePending()
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "count": 0,
        })
    }

    return c.JSON(fiber.Map{
        "count": o,
    })
}
