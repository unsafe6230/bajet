package apitoken

import (
	"errors"

	"bajet/internal/pkg/log"
	"bajet/internal/platform/access"
	"bajet/internal/platform/httperror"

	"github.com/gofiber/fiber/v3"
)

const (
	devicesPath      = "/devices"
	pairingsPath     = "/device-pairings"
	pairingClaimPath = pairingsPath + "/claim"
)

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
	router.Post(devicesPath+"/:publicID/rotate", h.rotate)
	router.Delete(devicesPath+"/:publicID", h.revoke)

	router.Get(pairingsPath, h.listPairings)
	router.Post(pairingsPath, h.createPairing)
	router.Post(pairingClaimPath, h.claim)
	router.Delete(pairingsPath+"/:publicID", h.cancelPairing)
}

func (h *Handler) list(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return httperror.Write(c, fiber.StatusUnauthorized, "unauthorized", "Sesi tidak ditemukan.")
	}
	tokens, err := h.service.List(c.Context(), principal.UserID)
	if err != nil {
		return h.internal(c, "list device tokens failed", err)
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
		return badInput(c)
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

func (h *Handler) rotate(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return httperror.Write(c, fiber.StatusUnauthorized, "unauthorized", "Sesi tidak ditemukan.")
	}
	created, err := h.service.Rotate(c.Context(), principal.UserID, c.Params("publicID"))
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(CreatedResponse{Token: created.Token, Device: toResponse(created.Device)})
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

func (h *Handler) createPairing(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return httperror.Write(c, fiber.StatusUnauthorized, "unauthorized", "Sesi tidak ditemukan.")
	}
	var request PairingRequest
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	created, err := h.service.CreatePairing(c.Context(), principal.UserID, request)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(created)
}

func (h *Handler) claim(c fiber.Ctx) error {
	var request ClaimRequest
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	claimed, err := h.service.Claim(c.Context(), request, c.IP())
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(claimed)
}

func (h *Handler) listPairings(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return httperror.Write(c, fiber.StatusUnauthorized, "unauthorized", "Sesi tidak ditemukan.")
	}
	pairings, err := h.service.ListPairings(c.Context(), principal.UserID)
	if err != nil {
		return h.internal(c, "list pairings failed", err)
	}
	items := make([]PairingResponse, 0, len(pairings))
	for _, pairing := range pairings {
		items = append(items, pairing.Response())
	}
	return c.JSON(PairingListResponse{Items: items})
}

func (h *Handler) cancelPairing(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return httperror.Write(c, fiber.StatusUnauthorized, "unauthorized", "Sesi tidak ditemukan.")
	}
	if err := h.service.CancelPairing(
		c.Context(),
		principal.UserID,
		c.Params("publicID"),
	); err != nil {
		return h.writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) writeError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrInvalidCode):
		return httperror.Write(
			c,
			fiber.StatusUnauthorized,
			"invalid_pairing_code",
			"Kode tidak dikenali.",
		)
	case errors.Is(err, ErrPairingExpired):
		return httperror.Write(c, fiber.StatusGone, "pairing_expired", "Kode sudah kedaluwarsa.")
	case errors.Is(err, ErrPairingLocked):
		return httperror.Write(
			c,
			fiber.StatusTooManyRequests,
			"pairing_locked",
			"Terlalu banyak percobaan. Coba lagi nanti.",
		)
	case errors.Is(err, ErrAlreadyRevoked):
		return httperror.Write(
			c,
			fiber.StatusConflict,
			"already_revoked",
			"Perangkat sudah dicabut.",
		)
	case errors.Is(err, ErrBudgetRequired):
		return httperror.Write(
			c,
			fiber.StatusUnprocessableEntity,
			"budget_required",
			"Anggaran tidak ditemukan.",
		)
	case errors.Is(err, ErrNotFound):
		return httperror.Write(c, fiber.StatusNotFound, "not_found", "Perangkat tidak ditemukan.")
	case errors.Is(err, ErrInvalidName),
		errors.Is(err, ErrInvalidClient),
		errors.Is(err, ErrInvalidScope):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "invalid_device", err.Error())
	default:
		return h.internal(c, "device token request failed", err)
	}
}

func badInput(c fiber.Ctx) error {
	return httperror.Write(
		c,
		fiber.StatusBadRequest,
		"invalid_body",
		"Format permintaan tidak dikenali.",
	)
}

func (h *Handler) internal(c fiber.Ctx, message string, err error) error {
	log.ForRequest(h.log, c.RequestID()).Errorw(message, "error", err)
	return httperror.Write(
		c,
		fiber.StatusInternalServerError,
		"internal",
		"Gagal memproses perangkat.",
	)
}
