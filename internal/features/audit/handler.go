package audit

import (
	"strconv"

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
	return &Handler{service: service, log: logger.Scope("audit.http")}
}

func (h *Handler) List(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return httperror.Write(c, fiber.StatusUnauthorized, "unauthorized", "Sesi tidak ditemukan.")
	}
	scope, ok := access.InBudget(principal)
	if !ok {
		return httperror.Write(c, fiber.StatusNotFound, "not_found", "Anggaran tidak ditemukan.")
	}
	if scope.Role != access.BudgetOwner {
		return httperror.Write(
			c,
			fiber.StatusForbidden,
			"forbidden",
			"Hanya pemilik anggaran yang dapat melihat aktivitas.",
		)
	}
	events, page, err := h.service.List(c.Context(), scope.ID, ListQuery{
		Page:    queryInt(c, "page"),
		PerPage: queryInt(c, "per_page"),
		Action:  c.Query("action"),
	})
	if err != nil {
		log.ForRequest(h.log, c.RequestID()).Errorw("list audit events failed", "error", err)
		return httperror.Write(
			c,
			fiber.StatusInternalServerError,
			"internal",
			"Gagal membaca aktivitas.",
		)
	}
	items := make([]EventResponse, 0, len(events))
	for _, event := range events {
		items = append(items, event.Response())
	}
	return c.JSON(ListResponse{Items: items, Page: page})
}

func queryInt(c fiber.Ctx, name string) int {
	value, err := strconv.Atoi(c.Query(name))
	if err != nil {
		return 0
	}
	return value
}
