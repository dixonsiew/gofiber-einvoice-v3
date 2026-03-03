package document

import (
    "einvoice/controller/document"
    "github.com/gofiber/fiber/v2"
)

func SetupRoutes(router fiber.Router) {
    inv := router.Group("/documents")
    inv.Put("/:uuid/cancel", document.PutCancelDocument)
    inv.Put("/:uuid/reject", document.PutRejectDocument)
    inv.Get("/recent", document.GetRecentDocuments)
    inv.Get("/documentsubmissions/:submissionUid", document.GetSubmissions)
    inv.Get("/:uuid/details", document.GetDocumentsDetails)
    inv.Get("/:uuid/raw", document.GetDocumentsRaw)
    inv.Get("/:uuid/xml", document.GetDocumentXml)
}
