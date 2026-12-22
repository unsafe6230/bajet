package sitesettings

import (
	"errors"

	"bajet/internal/pkg/log"
	"bajet/internal/platform/httperror"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service *Service
	log     *log.Logger
}

func NewHandler(service *Service, logger *log.Logger) *Handler {
	return &Handler{service: service, log: logger.Scope("sitesettings")}
}

func (h *Handler) AdminGet(c fiber.Ctx) error {
	response, err := h.service.Admin(c.Context())
	if err != nil {
		return h.internal(c, "read site settings failed", err)
	}
	return c.JSON(response)
}

func (h *Handler) AdminUpdate(c fiber.Ctx) error {
	var request UpdateRequest
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	response, err := h.service.Update(c.Context(), request)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(response)
}

func (h *Handler) Public(c fiber.Ctx) error {
	response, err := h.service.Public(c.Context())
	if err != nil {
		return h.internal(c, "read public auth providers failed", err)
	}
	return c.JSON(response)
}

func (h *Handler) writeError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrInvalid):
		return badInput(c)
	case errors.Is(err, ErrUnknownProvider):
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			ErrUnknownProvider.Error(),
		)
	default:
		return h.internal(c, "site settings request failed", err)
	}
}

func (h *Handler) internal(c fiber.Ctx, message string, err error) error {
	log.ForRequest(h.log, c.RequestID()).Errorw(message, "error", err)
	return httperror.Write(
		c,
		fiber.StatusInternalServerError,
		"internal",
		"Gagal memproses pengaturan situs.",
	)
}

func badInput(c fiber.Ctx) error {
	return httperror.Write(
		c,
		fiber.StatusBadRequest,
		"invalid_input",
		"Pengaturan situs tidak valid.",
	)
}
