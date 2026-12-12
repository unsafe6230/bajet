package transactions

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
	return &Handler{service: service, log: logger.Scope("transactions")}
}

func (h *Handler) List(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	items, page, err := h.service.List(c.Context(), scope.ID, ListQuery{
		AccountPublicID:  c.Query("account_id"),
		CategoryPublicID: c.Query("category_id"),
		Month:            c.Query("month"),
		State:            c.Query("state"),
		Q:                c.Query("q"),
		Page:             queryInt(c, "page"),
		PerPage:          queryInt(c, "per_page"),
	})
	if err != nil {
		return h.writeError(c, err)
	}
	responses := make([]Response, 0, len(items))
	for _, item := range items {
		responses = append(responses, item.Response())
	}
	return c.JSON(ListResponse{Items: responses, Page: page})
}

func (h *Handler) Get(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	item, err := h.service.Get(c.Context(), scope.ID, c.Params("transactionID"))
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(item.Response())
}

func (h *Handler) Create(c fiber.Ctx) error {
	principal := principal(c)
	scope, ok := access.InBudget(principal)
	if !ok {
		return notFound(c)
	}
	var request CreateRequest
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	created, err := h.service.Create(c.Context(), scope.ID, principal.UserID, request)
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
	updated, err := h.service.Update(c.Context(), scope.ID, c.Params("transactionID"), request)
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
	if err := h.service.Delete(c.Context(), scope.ID, c.Params("transactionID")); err != nil {
		return h.writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) Transfer(c fiber.Ctx) error {
	principal := principal(c)
	scope, ok := access.InBudget(principal)
	if !ok {
		return notFound(c)
	}
	var request TransferRequest
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	created, err := h.service.Transfer(c.Context(), scope.ID, principal.UserID, request)
	if err != nil {
		return h.writeError(c, err)
	}
	responses := make([]Response, 0, len(created))
	for _, item := range created {
		responses = append(responses, item.Response())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"items": responses})
}

func (h *Handler) writeError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return notFound(c)
	case errors.Is(err, ErrForeignAccount):
		return notFound(c)
	case errors.Is(err, ErrAccountNotFound):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "account_not_found",
			"Rekening tidak ditemukan.")
	case errors.Is(err, ErrCategoryNotFound):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "category_not_found",
			"Pos tidak ditemukan.")
	case errors.Is(err, ErrPayeeNotFound):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "payee_not_found",
			"Penerima tidak ditemukan.")
	case errors.Is(err, ErrCategoryOnlyForCardPayment):
		return httperror.Write(
			c, fiber.StatusUnprocessableEntity, "category_only_for_card_payment",
			ErrCategoryOnlyForCardPayment.Error(),
		)
	case errors.Is(err, ErrAmountZero):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "amount_zero",
			"Nominal transaksi tidak boleh nol.")
	case errors.Is(err, ErrSplitMismatch):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "split_mismatch",
			"Jumlah anak split harus sama dengan nominal induk.")
	case errors.Is(err, ErrSplitNeedsCategory):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "split_needs_category",
			"Setiap anak split wajib punya pos.")
	case errors.Is(err, ErrSameAccount):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "same_account",
			"Pindah dana harus ke rekening yang berbeda.")
	case errors.Is(err, ErrInvalidState):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "invalid_state",
			"Status transaksi tidak dikenal.")
	case errors.Is(err, ErrInvalidDate):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "invalid_date",
			"Tanggal transaksi tidak valid.")
	case errors.Is(err, ErrInvalid):
		return badInput(c)
	default:
		return h.internal(c, "transaction request failed", err)
	}
}

func (h *Handler) internal(c fiber.Ctx, message string, err error) error {
	log.ForRequest(h.log, c.RequestID()).Errorw(message, "error", err)
	return httperror.Write(c, fiber.StatusInternalServerError, "internal",
		"Gagal memproses transaksi.")
}

func principal(c fiber.Ctx) access.Principal {
	value, _ := access.From(c)
	return value
}

func notFound(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusNotFound, "not_found", "Transaksi tidak ditemukan.")
}

func badInput(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusUnprocessableEntity, "invalid_input",
		"Data transaksi tidak valid.")
}

func queryInt(c fiber.Ctx, name string) int {
	value, err := strconv.Atoi(c.Query(name))
	if err != nil {
		return 0
	}
	return value
}
