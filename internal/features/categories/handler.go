package categories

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
	return &Handler{service: service, log: logger.Scope("categories")}
}

func (h *Handler) List(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	items, groups, err := h.service.List(c.Context(), scope.ID)
	if err != nil {
		return h.internal(c, "list categories failed", err)
	}
	categories := make([]CategoryResponse, 0, len(items))
	for _, item := range items {
		categories = append(categories, item.Response())
	}
	return c.JSON(fiber.Map{
		"items": categories, "groups": groupResponses(groups), "page": unpaged(len(categories)),
	})
}

func (h *Handler) ListGroups(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	groups, err := h.service.ListGroups(c.Context(), scope.ID)
	if err != nil {
		return h.internal(c, "list category groups failed", err)
	}
	return c.JSON(fiber.Map{"items": groupResponses(groups), "page": unpaged(len(groups))})
}

func (h *Handler) CreateGroup(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	var request GroupRequest
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	group, err := h.service.CreateGroup(c.Context(), scope.ID, request)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(group.Response())
}

func (h *Handler) UpdateGroup(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	var request GroupRequest
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	group, err := h.service.UpdateGroup(c.Context(), scope.ID, c.Params("groupID"), request)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(group.Response())
}

func (h *Handler) ReorderGroups(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	var request OrderRequest
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	groups, err := h.service.ReorderGroups(c.Context(), scope.ID, request)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(fiber.Map{"items": groupResponses(groups), "page": unpaged(len(groups))})
}

func (h *Handler) DeleteGroup(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	if err := h.service.DeleteGroup(c.Context(), scope.ID, c.Params("groupID")); err != nil {
		return h.writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) Create(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	var request CategoryRequest
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	category, err := h.service.Create(c.Context(), scope.ID, request)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(category.Response())
}

func (h *Handler) Update(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	var request CategoryRequest
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	category, err := h.service.Update(c.Context(), scope.ID, c.Params("categoryID"), request)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(category.Response())
}

func (h *Handler) ReorderCategories(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	var request CategoryOrderRequest
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	items, groups, err := h.service.ReorderCategories(c.Context(), scope.ID, request)
	if err != nil {
		return h.writeError(c, err)
	}
	categories := make([]CategoryResponse, 0, len(items))
	for _, item := range items {
		categories = append(categories, item.Response())
	}
	return c.JSON(fiber.Map{
		"items": categories, "groups": groupResponses(groups), "page": unpaged(len(categories)),
	})
}

func (h *Handler) Delete(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	if err := h.service.Delete(c.Context(), scope.ID, c.Params("categoryID")); err != nil {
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
	case errors.Is(err, ErrCategoryInUse):
		return httperror.Write(c, fiber.StatusConflict, "category_in_use",
			"Pos ini masih dipakai transaksi; pos disembunyikan, riwayat tetap utuh.")
	case errors.Is(err, ErrGroupInUse):
		return httperror.Write(c, fiber.StatusConflict, "group_in_use",
			"Kelompok ini masih punya pos.")
	case errors.Is(err, ErrLocked):
		return httperror.Write(c, fiber.StatusConflict, "locked",
			"Urutan pos ini dikunci.")
	default:
		return h.internal(c, "category request failed", err)
	}
}

func (h *Handler) internal(c fiber.Ctx, message string, err error) error {
	log.ForRequest(h.log, c.RequestID()).Errorw(message, "error", err)
	return httperror.Write(c, fiber.StatusInternalServerError, "internal",
		"Gagal memproses pos.")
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
	return httperror.Write(c, fiber.StatusNotFound, "not_found", "Pos tidak ditemukan.")
}

func badInput(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusUnprocessableEntity, "invalid_input",
		"Data pos tidak valid.")
}

func groupResponses(groups []Group) []GroupResponse {
	result := make([]GroupResponse, 0, len(groups))
	for _, group := range groups {
		result = append(result, group.Response())
	}
	return result
}
