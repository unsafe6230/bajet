package apitoken

import (
	"errors"

	"bajet/internal/pkg/log"
	"bajet/internal/platform/access"
	"bajet/internal/platform/httperror"

	"github.com/gofiber/fiber/v3"
)

const devicesPath = "/api/v1/devices"

type Handler struct {
	service *Service
	log     *log.Logger
}

func NewHandler(service *Service, logger *log.Logger) *Handler {
	return &Handler{service: service, log: logger.Scope("devices")}
}

func (h *Handler) Register(router fiber.Router) {
	router.Get(devicesPath, h.list)
	router.Post(devicesPath, h.create)
	router.Delete(devicesPath+"/:publicID", h.revoke)
}

func (h *Handler) list(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return httperror.Write(c, fiber.StatusUnauthorized, "unauthorized", "Sesi tidak ditemukan.")
	}
	tokens, err := h.service.List(c.Context(), principal.UserID)
	if err != nil {
		log.ForRequest(h.log, c.RequestID()).Errorw("list device tokens failed", "error", err)
		return httperror.Write(
			c,
			fiber.StatusInternalServerError,
			"internal",
			"Gagal membaca perangkat.",
		)
	}
	items := make([]DeviceResponse, 0, len(tokens))
	for _, token := range tokens {
		items = append(items, toResponse(token))
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h *Handler) create(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return httperror.Write(c, fiber.StatusUnauthorized, "unauthorized", "Sesi tidak ditemukan.")
	}
	var request CreateRequest
	if err := c.Bind().Body(&request); err != nil {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_body",
			"Format permintaan tidak dikenali.",
		)
	}
	created, err := h.service.Create(c.Context(), principal.UserID, request)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(CreatedResponse{
		Token:  created.Token,
		Device: toResponse(created.Device),
	})
}

func (h *Handler) revoke(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return httperror.Write(c, fiber.StatusUnauthorized, "unauthorized", "Sesi tidak ditemukan.")
	}
	if err := h.service.Revoke(c.Context(), principal.UserID, c.Params("publicID")); err != nil {
		return h.writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) writeError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return httperror.Write(c, fiber.StatusNotFound, "not_found", "Perangkat tidak ditemukan.")
	case errors.Is(err, ErrInvalidName),
		errors.Is(err, ErrInvalidClient),
		errors.Is(err, ErrInvalidScope):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "invalid_device", err.Error())
	default:
		log.ForRequest(h.log, c.RequestID()).Errorw("device token request failed", "error", err)
		return httperror.Write(
			c,
			fiber.StatusInternalServerError,
			"internal",
			"Gagal memproses perangkat.",
		)
	}
}
