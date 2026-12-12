package accounts

import (
	"errors"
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
	return &Handler{service: service, log: logger.Scope("accounts")}
}

func (h *Handler) List(c fiber.Ctx) error {
	scope, ok := access.InBudget(mustPrincipal(c))
	if !ok {
		return notFound(c)
	}
	items, err := h.service.List(c.Context(), scope.ID)
	if err != nil {
		return h.internal(c, "list accounts failed", err)
	}
	responses := make([]AccountResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, item.Response())
	}
	return c.JSON(fiber.Map{"items": responses, "page": unpaged(len(responses))})
}

func (h *Handler) Get(c fiber.Ctx) error {
	scope, ok := access.InBudget(mustPrincipal(c))
	if !ok {
		return notFound(c)
	}
	account, err := h.service.Get(c.Context(), scope.ID, c.Params("accountID"))
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(account.Response())
}

func (h *Handler) Create(c fiber.Ctx) error {
	scope, ok := access.InBudget(mustPrincipal(c))
	if !ok {
		return notFound(c)
	}
	var request CreateRequest
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	account, err := h.service.Create(
		c.Context(),
		scope.ID,
		mustPrincipal(c).UserID,
		request,
	)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(account.Response())
}

func (h *Handler) Update(c fiber.Ctx) error {
	scope, ok := access.InBudget(mustPrincipal(c))
	if !ok {
		return notFound(c)
	}
	var request UpdateRequest
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	account, err := h.service.Update(c.Context(), scope.ID, c.Params("accountID"), request)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(account.Response())
}

func (h *Handler) Delete(c fiber.Ctx) error {
	scope, ok := access.InBudget(mustPrincipal(c))
	if !ok {
		return notFound(c)
	}
	if err := h.service.Delete(c.Context(), scope.ID, c.Params("accountID")); err != nil {
		return h.writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) Reconcile(c fiber.Ctx) error {
	principal := mustPrincipal(c)
	scope, ok := access.InBudget(principal)
	if !ok {
		return notFound(c)
	}
	var request ReconcileRequest
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	created, err := h.service.Reconcile(
		c.Context(), scope.ID, principal.UserID, c.Params("accountID"), request,
	)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(created.Response())
}

func (h *Handler) writeError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return notFound(c)
	case errors.Is(err, ErrInvalid):
		return badInput(c)
	case errors.Is(err, ErrAccountHasBalance):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "account_has_balance",
			"Rekening masih punya saldo; kosongkan dulu sebelum ditutup.")
	case errors.Is(err, ErrAccountInUse):
		return httperror.Write(c, fiber.StatusConflict, "account_in_use",
			"Rekening masih punya transaksi.")
	default:
		return h.internal(c, "account request failed", err)
	}
}

func (h *Handler) internal(c fiber.Ctx, message string, err error) error {
	log.ForRequest(h.log, c.RequestID()).Errorw(message, "error", err)
	return httperror.Write(c, fiber.StatusInternalServerError, "internal",
		"Gagal memproses rekening.")
}

func unpaged(total int) fiber.Map {
	perPage := total
	if perPage < 1 {
		perPage = 1
	}
	return fiber.Map{"page": 1, "per_page": perPage, "total": total, "has_next": false}
}

func mustPrincipal(c fiber.Ctx) access.Principal {
	principal, _ := access.From(c)
	return principal
}

func notFound(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusNotFound, "not_found", "Rekening tidak ditemukan.")
}

func badInput(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusUnprocessableEntity, "invalid_input",
		"Data rekening tidak valid.")
}

var _ = strconv.Itoa
