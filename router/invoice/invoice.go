package invoice

import (
    "einvoice/controller/invoice"
    "github.com/gofiber/fiber/v2"
)

func SetupRoutes(router fiber.Router) {
    inv := router.Group("/invoice")
    inv.Get("/events", invoice.GetInvoiceEvent)
    inv.Get("/xml/:seqno", invoice.GetInvoiceXml)
    inv.Get("/submit", invoice.GetInvoiceSubmit)
    inv.Get("/submit/doc", invoice.GetInvoiceSubmittedDoc)
    inv.Put("/submit/doc/qr/:uuid/:longid", invoice.UpdateInvoiceSubmittedDocQr)
    inv.Get("/submit/doc/qr/:uuid", invoice.GetInvoiceSubmittedDocQr)
    inv.Get("/72hr", invoice.GetInvoiceCsv72)
    inv.Get("/pending", invoice.GetInvoicePending)
}
