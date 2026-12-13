package export

import (
	"bufio"
	"time"

	"bajet/internal/pkg/log"
	"bajet/internal/platform/access"
	"bajet/internal/platform/clock"
	"bajet/internal/platform/httperror"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service *Service
	now     func() time.Time
	log     *log.Logger
}

func NewHandler(service *Service, now func() time.Time, logger *log.Logger) *Handler {
	if now == nil {
		now = clock.System
	}
	return &Handler{service: service, now: now, log: logger.Scope("export.http")}
}

// Export streams the default budget as CSV (a zip) or JSON. Headers are set
// before the first row, so a large ledger never becomes one response buffer.
func (h *Handler) Export(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return httperror.Write(c, fiber.StatusNotFound, "not_found", "Anggaran tidak ditemukan.")
	}
	format := Format(c.Query("format", string(FormatJSON)))
	if format != FormatCSV && format != FormatJSON {
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "invalid_format",
			"Format harus csv atau json.")
	}
	stamp := h.now().UTC().Format("20060102-150405")
	name := "bajet-export-" + stamp + ".json"
	contentType := fiber.MIMEApplicationJSON
	if format == FormatCSV {
		name = "bajet-export-" + stamp + ".csv.zip"
		contentType = "application/zip"
	}
	c.Set(fiber.HeaderContentType, contentType)
	c.Set(fiber.HeaderContentDisposition, "attachment; filename=\""+name+"\"")

	var writeErr error
	err := c.SendStreamWriter(func(writer *bufio.Writer) {
		if format == FormatCSV {
			writeErr = h.service.WriteCSV(c.Context(), scope.PublicID, writer)
			return
		}
		writeErr = h.service.WriteJSON(c.Context(), scope.PublicID, writer)
	})
	if err != nil {
		return err
	}
	if writeErr != nil {
		log.ForRequest(h.log, c.RequestID()).Errorw("stream export failed", "error", writeErr)
	}
	return nil
}

func principal(c fiber.Ctx) access.Principal {
	value, _ := access.From(c)
	return value
}
