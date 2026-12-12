package setup

import (
	"errors"
	"strings"

	"bajet/internal/pkg/log"
	"bajet/internal/platform/httperror"
	"bajet/internal/platform/password"

	"github.com/gofiber/fiber/v3"
)

// Sessions signs the new administrator in after setup; the composition root
// owns the cookie.
type Sessions interface {
	StartSetup(c fiber.Ctx, initialized Initialized) error
}

type Handler struct {
	service  *Service
	sessions Sessions
	log      *log.Logger
}

func NewHandler(service *Service, sessions Sessions, logger *log.Logger) *Handler {
	return &Handler{service: service, sessions: sessions, log: logger.Scope("setup")}
}

func (h *Handler) Status(c fiber.Ctx) error {
	required, err := h.service.Required(c.Context())
	if err != nil {
		return h.internal(c, "read setup status failed", err)
	}
	return c.JSON(StatusResponse{Required: required})
}

func (h *Handler) Initialize(c fiber.Ctx) error {
	var request Request
	if err := c.Bind().Body(&request); err != nil {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Format permintaan tidak dikenali.",
		)
	}
	initialized, err := h.service.Initialize(c.Context(), request)
	if err != nil {
		return h.writeError(c, err)
	}
	if err := h.sessions.StartSetup(c, initialized); err != nil {
		return h.internal(c, "start session after setup failed", err)
	}
	return c.Status(fiber.StatusCreated).JSON(initialized.Response())
}

func (h *Handler) writeError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrAlreadyInitialized):
		return httperror.Write(
			c,
			fiber.StatusConflict,
			"already_initialized",
			ErrAlreadyInitialized.Error(),
		)
	case errors.Is(err, ErrInvalid):
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Periksa nama pengguna, nama anggaran, dan bulan awal.",
		)
	case isPasswordPolicy(err):
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			strings.TrimSpace(err.Error()),
		)
	default:
		return h.internal(c, "setup failed", err)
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
		"Gagal menyiapkan aplikasi.",
	)
}
