package budget

import (
	"errors"

	"bajet/internal/pkg/log"
	"bajet/internal/platform/access"
	"bajet/internal/platform/httperror"

	"github.com/gofiber/fiber/v3"
)

// Handler serves the budget endpoints. The :id routes are only reachable after
// the membership middleware ran, so a non-member never gets here.
type Handler struct {
	service *Service
	log     *log.Logger
}

func NewHandler(service *Service, logger *log.Logger) *Handler {
	return &Handler{service: service, log: logger.Scope("budget")}
}

func (h *Handler) List(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return h.unauthorized(c)
	}
	items, err := h.service.List(c.Context(), principal.UserID)
	if err != nil {
		return h.internal(c, "list budgets failed", err)
	}
	responses := make([]BudgetResponse, 0, len(items))
	for _, entry := range items {
		responses = append(responses, entry.Response())
	}
	return c.JSON(fiber.Map{"items": responses})
}

func (h *Handler) Create(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return h.unauthorized(c)
	}
	var request CreateRequest
	if err := c.Bind().Body(&request); err != nil {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Format permintaan tidak dikenali.",
		)
	}
	created, err := h.service.Create(c.Context(), principal.UserID, request)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(created.Response())
}

func (h *Handler) Get(c fiber.Ctx) error {
	scope, ok := h.scope(c)
	if !ok {
		return h.notFound(c)
	}
	stored, err := h.service.Get(c.Context(), scope.PublicID)
	if err != nil {
		return h.writeError(c, err)
	}
	stored.Role = string(scope.Role)
	return c.JSON(stored.Response())
}

func (h *Handler) Update(c fiber.Ctx) error {
	scope, ok := h.scope(c)
	if !ok {
		return h.notFound(c)
	}
	var request UpdateRequest
	if err := c.Bind().Body(&request); err != nil {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Format permintaan tidak dikenali.",
		)
	}
	updated, err := h.service.Update(c.Context(), string(scope.Role), scope.PublicID, request)
	if err != nil {
		return h.writeError(c, err)
	}
	updated.Role = string(scope.Role)
	return c.JSON(updated.Response())
}

func (h *Handler) ListMembers(c fiber.Ctx) error {
	scope, ok := h.scope(c)
	if !ok {
		return h.notFound(c)
	}
	role := string(scope.Role)
	members, err := h.service.Members(c.Context(), Membership{
		ID: scope.ID, PublicID: scope.PublicID, Role: role,
	})
	if err != nil {
		return h.internal(c, "list members failed", err)
	}
	return c.JSON(fiber.Map{"items": memberResponses(members)})
}

func (h *Handler) AddMember(c fiber.Ctx) error {
	scope, ok := h.scope(c)
	if !ok {
		return h.notFound(c)
	}
	var request AddMemberRequest
	if err := c.Bind().Body(&request); err != nil {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Format permintaan tidak dikenali.",
		)
	}
	role := string(scope.Role)
	members, err := h.service.AddMember(c.Context(), role, Membership{
		ID: scope.ID, PublicID: scope.PublicID, Role: role,
	}, request)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"items": memberResponses(members)})
}

func (h *Handler) RemoveMember(c fiber.Ctx) error {
	scope, ok := h.scope(c)
	if !ok {
		return h.notFound(c)
	}
	role := string(scope.Role)
	members, err := h.service.RemoveMember(
		c.Context(),
		role,
		Membership{ID: scope.ID, PublicID: scope.PublicID, Role: role},
		c.Params("userID"),
	)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(fiber.Map{"items": memberResponses(members)})
}

func (h *Handler) scope(c fiber.Ctx) (access.Budget, bool) {
	principal, ok := access.From(c)
	if !ok {
		return access.Budget{}, false
	}
	return access.InBudget(principal)
}

func (h *Handler) writeError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return h.notFound(c)
	case errors.Is(err, ErrForbidden):
		return httperror.Write(c, fiber.StatusForbidden, "forbidden", ErrForbidden.Error())
	case errors.Is(err, ErrLastOwner):
		return httperror.Write(c, fiber.StatusConflict, "last_owner", ErrLastOwner.Error())
	case errors.Is(err, ErrMemberTaken):
		return httperror.Write(c, fiber.StatusConflict, "not_a_member", ErrMemberTaken.Error())
	case errors.Is(err, ErrInvalid):
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Data anggaran tidak valid.",
		)
	default:
		return h.internal(c, "budget request failed", err)
	}
}

func (h *Handler) notFound(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusNotFound, "not_found", "Anggaran tidak ditemukan.")
}

func (h *Handler) unauthorized(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusUnauthorized, "unauthorized", "Sesi tidak ditemukan.")
}

func (h *Handler) internal(c fiber.Ctx, message string, err error) error {
	log.ForRequest(h.log, c.RequestID()).Errorw(message, "error", err)
	return httperror.Write(
		c,
		fiber.StatusInternalServerError,
		"internal",
		"Gagal memproses anggaran.",
	)
}

func memberResponses(members []Member) []MemberResponse {
	responses := make([]MemberResponse, 0, len(members))
	for _, member := range members {
		responses = append(responses, member.Response())
	}
	return responses
}
