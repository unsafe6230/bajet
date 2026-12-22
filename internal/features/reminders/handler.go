package reminders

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
	return &Handler{service: service, log: logger.Scope("reminders")}
}

func (h *Handler) List(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	items, err := h.service.List(c.Context(), scope.ID)
	if err != nil {
		return h.internal(c, "list reminders failed", err)
	}
	result := make([]ReminderResponse, 0, len(items))
	for _, item := range items {
		result = append(result, item.Response())
	}
	return c.JSON(fiber.Map{"items": result, "page": unpaged(len(result))})
}

func (h *Handler) Calendar(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	result, err := h.service.Calendar(c.Context(), scope.ID, c.Query("from"), c.Query("to"))
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(result)
}

func (h *Handler) Create(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	var request CreateRequest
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
	var request UpdateRequest
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	updated, err := h.service.Update(c.Context(), scope.ID, c.Params("reminderID"), request)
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
	if err := h.service.Delete(c.Context(), scope.ID, c.Params("reminderID")); err != nil {
		return h.writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) Complete(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	updated, err := h.service.Complete(c.Context(), scope.ID, c.Params("reminderID"))
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(updated.Response())
}

func (h *Handler) writeError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return notFound(c)
	case errors.Is(err, ErrInvalid):
		return badInput(c)
	case errors.Is(err, ErrCategoryNotFound):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "category_not_found",
			"Pos tidak ditemukan.")
	case errors.Is(err, ErrAlreadyDone):
		return httperror.Write(c, fiber.StatusConflict, "already_done",
			"Pengingat ini sudah selesai.")
	default:
		return h.internal(c, "reminder request failed", err)
	}
}

func (h *Handler) internal(c fiber.Ctx, message string, err error) error {
	log.ForRequest(h.log, c.RequestID()).Errorw(message, "error", err)
	return httperror.Write(c, fiber.StatusInternalServerError, "internal",
		"Gagal memproses pengingat.")
}

func principal(c fiber.Ctx) access.Principal {
	value, _ := access.From(c)
	return value
}

func notFound(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusNotFound, "not_found", "Pengingat tidak ditemukan.")
}

func badInput(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusUnprocessableEntity, "invalid_input",
		"Data pengingat tidak valid.")
}

func unpaged(total int) fiber.Map {
	perPage := total
	if perPage < 1 {
		perPage = 1
	}
	return fiber.Map{"page": 1, "per_page": perPage, "total": total, "has_next": false}
}
