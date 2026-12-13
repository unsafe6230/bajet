package backup

import (
	"errors"

	"bajet/internal/pkg/log"
	"bajet/internal/platform/access"
	"bajet/internal/platform/httperror"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service *Service
	log     *log.Logger
}

func NewHandler(service *Service, logger *log.Logger) *Handler {
	return &Handler{service: service, log: logger.Scope("backup.http")}
}

func (h *Handler) Status(c fiber.Ctx) error {
	status, err := h.service.Status()
	if err != nil {
		return h.internal(c, "read backup status", err)
	}
	return c.JSON(status)
}

func (h *Handler) Create(c fiber.Ctx) error {
	actor := actorFrom(c)
	file, err := h.service.Start(c.Context(), actor)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(file)
}

func (h *Handler) Prune(c fiber.Ctx) error {
	request := pruneRequest{Keep: 5}
	if len(c.Body()) > 0 {
		if err := c.Bind().Body(&request); err != nil {
			return badInput(c)
		}
	}
	removed, err := h.service.Prune(request.Keep)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(pruneResponse{Removed: removed, Keep: request.Keep})
}

func (h *Handler) Download(c fiber.Ctx) error {
	path, err := h.service.Path(c.Params("filename"))
	if err != nil {
		return h.writeError(c, err)
	}
	c.Set(fiber.HeaderContentType, "application/gzip")
	c.Set(
		fiber.HeaderContentDisposition,
		"attachment; filename=\""+c.Params("filename")+"\"",
	)
	return c.SendFile(path)
}

func (h *Handler) Delete(c fiber.Ctx) error {
	if err := h.service.Delete(c.Params("filename")); err != nil {
		return h.writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

type pruneRequest struct {
	Keep int `json:"keep"`
}

type pruneResponse struct {
	Removed []File `json:"removed"`
	Keep    int    `json:"keep"`
}

func actorFrom(c fiber.Ctx) Actor {
	principal, _ := access.From(c)
	scope, ok := access.InBudget(principal)
	actor := Actor{
		UserID:    &principal.UserID,
		IP:        c.IP(),
		UserAgent: c.Get(fiber.HeaderUserAgent),
	}
	if ok {
		budgetID := scope.ID
		actor.BudgetID = &budgetID
	}
	return actor
}

func (h *Handler) writeError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrRunning):
		return httperror.Write(c, fiber.StatusConflict, "backup_running",
			"Masih ada cadangan yang sedang dibuat.")
	case errors.Is(err, ErrInvalidFilename):
		return httperror.Write(c, fiber.StatusBadRequest, "invalid_filename",
			"Nama berkas cadangan tidak valid.")
	case errors.Is(err, ErrNotFound):
		return httperror.Write(c, fiber.StatusNotFound, "not_found",
			"Cadangan tidak ditemukan.")
	case errors.Is(err, ErrTargetNotEmpty):
		return httperror.Write(c, fiber.StatusConflict, "target_not_empty",
			"Direktori tujuan sudah berisi data.")
	case errors.Is(err, ErrSchemaNewer):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "backup_dari_versi_lebih_baru",
			"Cadangan berasal dari versi aplikasi yang lebih baru.")
	default:
		return h.internal(c, "backup request failed", err)
	}
}

func (h *Handler) internal(c fiber.Ctx, message string, err error) error {
	log.ForRequest(h.log, c.RequestID()).Errorw(message, "error", err)
	return httperror.Write(c, fiber.StatusInternalServerError, "internal",
		"Cadangan gagal diproses.")
}

func badInput(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusUnprocessableEntity, "invalid_input",
		"Data tidak valid.")
}
