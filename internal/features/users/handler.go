package users

import (
	"errors"
	"strings"

	"bajet/internal/pkg/log"
	"bajet/internal/platform/access"
	"bajet/internal/platform/httperror"
	"bajet/internal/platform/password"

	"github.com/gofiber/fiber/v3"
)

// Handler serves the account endpoints. Routes are registered in bootstrap so
// the admin requirement is visible in one route table.
type Handler struct {
	service *Service
	log     *log.Logger
}

func NewHandler(service *Service, logger *log.Logger) *Handler {
	return &Handler{service: service, log: logger.Scope("users")}
}

func (h *Handler) List(c fiber.Ctx) error {
	items, err := h.service.List(c.Context())
	if err != nil {
		return h.internal(c, "list users failed", err)
	}
	responses := make([]UserResponse, 0, len(items))
	for _, user := range items {
		responses = append(responses, user.Response())
	}
	return c.JSON(fiber.Map{"items": responses})
}

func (h *Handler) Get(c fiber.Ctx) error {
	user, err := h.service.Get(c.Context(), c.Params("publicID"))
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(user.Response())
}

func (h *Handler) Create(c fiber.Ctx) error {
	var request CreateRequest
	if err := c.Bind().Body(&request); err != nil {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Format permintaan tidak dikenali.",
		)
	}
	user, err := h.service.Create(c.Context(), CreateInput(request))
	if err != nil {
		return h.writeError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(user.Response())
}

func (h *Handler) UpdateProfile(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return unauthorized(c)
	}
	publicID := c.Params("publicID")
	if publicID == "" {
		publicID = principal.PublicID
	}
	if publicID != principal.PublicID && !principal.IsAdmin {
		return forbidden(c)
	}
	var request UpdateProfileRequest
	if err := c.Bind().Body(&request); err != nil {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Format permintaan tidak dikenali.",
		)
	}
	user, err := h.service.UpdateProfile(c.Context(), publicID, request)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(user.Response())
}

func (h *Handler) SetPassword(c fiber.Ctx) error {
	var request SetPasswordRequest
	if err := c.Bind().Body(&request); err != nil {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Format permintaan tidak dikenali.",
		)
	}
	if err := h.service.SetPassword(
		c.Context(),
		c.Params("publicID"),
		request.Password,
	); err != nil {
		return h.writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) ChangeOwnPassword(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return unauthorized(c)
	}
	var request struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Format permintaan tidak dikenali.",
		)
	}
	err := h.service.ChangeOwnPassword(
		c.Context(),
		principal.PublicID,
		request.CurrentPassword,
		request.NewPassword,
	)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) SetActive(c fiber.Ctx) error {
	var request SetActiveRequest
	if err := c.Bind().Body(&request); err != nil {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Format permintaan tidak dikenali.",
		)
	}
	if err := h.service.SetActive(c.Context(), c.Params("publicID"), request.IsActive); err != nil {
		return h.writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) SetAdmin(c fiber.Ctx) error {
	var request SetAdminRequest
	if err := c.Bind().Body(&request); err != nil {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Format permintaan tidak dikenali.",
		)
	}
	if err := h.service.SetAdmin(c.Context(), c.Params("publicID"), request.IsAdmin); err != nil {
		return h.writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) writeError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return httperror.Write(c, fiber.StatusNotFound, "not_found", "Pengguna tidak ditemukan.")
	case errors.Is(err, ErrUsernameTaken):
		return httperror.Write(c, fiber.StatusConflict, "username_taken", ErrUsernameTaken.Error())
	case errors.Is(err, ErrLastAdmin):
		return httperror.Write(c, fiber.StatusConflict, "last_admin", ErrLastAdmin.Error())
	case errors.Is(err, ErrInvalidInput):
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Data pengguna tidak valid.",
		)
	case errors.Is(err, ErrInvalidLocale):
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Bahasa harus id atau en.",
		)
	case errors.Is(err, ErrPasswordReused):
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			ErrPasswordReused.Error(),
		)
	case isPasswordPolicy(err):
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			strings.TrimSpace(err.Error()),
		)
	default:
		return h.internal(c, "users request failed", err)
	}
}

func isPasswordPolicy(err error) bool {
	return errors.Is(err, password.ErrPasswordTooShort) ||
		errors.Is(err, password.ErrPasswordTooLong)
}

func (h *Handler) internal(c fiber.Ctx, message string, err error) error {
	log.ForRequest(h.log, c.RequestID()).Errorw(message, "error", err)
	return httperror.Write(
		c,
		fiber.StatusInternalServerError,
		"internal",
		"Gagal memproses pengguna.",
	)
}

func unauthorized(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusUnauthorized, "unauthorized", "Sesi tidak ditemukan.")
}

func forbidden(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusForbidden, "forbidden", "Akses ditolak.")
}
