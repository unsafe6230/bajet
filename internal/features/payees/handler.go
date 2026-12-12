package payees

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
	return &Handler{service: service, log: logger.Scope("payees")}
}

func (h *Handler) List(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	items, err := h.service.List(c.Context(), scope.ID)
	if err != nil {
		return h.internal(c, "list payees failed", err)
	}
	responses := make([]Response, 0, len(items))
	for _, item := range items {
		responses = append(responses, item.Response())
	}
	return c.JSON(fiber.Map{"items": responses, "page": unpaged(len(responses))})
}

func (h *Handler) Create(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	var request Request
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	created, err := h.service.Create(c.Context(), scope.ID, request)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(created.Response())
}

func (h *Handler) Update(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	var request Request
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	updated, err := h.service.Update(c.Context(), scope.ID, c.Params("payeeID"), request)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(updated.Response())
}

func (h *Handler) Delete(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	if err := h.service.Delete(c.Context(), scope.ID, c.Params("payeeID")); err != nil {
		return h.writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) writeError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return notFound(c)
	case errors.Is(err, ErrInvalid):
		return badInput(c)
	case errors.Is(err, ErrCategory):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "category_not_found",
			"Pos yang dipilih tidak ada.")
	case errors.Is(err, ErrNameExists):
		return httperror.Write(c, fiber.StatusConflict, "payee_exists",
			"Penerima dengan nama itu sudah ada.")
	default:
		return h.internal(c, "payee request failed", err)
	}
}

func (h *Handler) internal(c fiber.Ctx, message string, err error) error {
	log.ForRequest(h.log, c.RequestID()).Errorw(message, "error", err)
	return httperror.Write(c, fiber.StatusInternalServerError, "internal",
		"Gagal memproses penerima.")
}

func unpaged(total int) fiber.Map {
	perPage := total
	if perPage < 1 {
		perPage = 1
	}
	return fiber.Map{"page": 1, "per_page": perPage, "total": total, "has_next": false}
}

func principal(c fiber.Ctx) access.Principal {
	value, _ := access.From(c)
	return value
}

func notFound(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusNotFound, "not_found", "Penerima tidak ditemukan.")
}

func badInput(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusUnprocessableEntity, "invalid_input",
		"Data penerima tidak valid.")
}
