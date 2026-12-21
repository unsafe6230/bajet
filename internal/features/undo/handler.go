package undo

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
	return &Handler{service: service, log: logger.Scope("undo")}
}

func (h *Handler) Tree(c fiber.Ctx) error {
	scope, ok := access.InBudget(mustPrincipal(c))
	if !ok {
		return notFound(c)
	}
	tree, err := h.service.Tree(c.Context(), scope.ID)
	if err != nil {
		return h.internal(c, "read undo tree failed", err)
	}
	return c.JSON(tree)
}

func (h *Handler) Undo(c fiber.Ctx) error {
	scope, ok := access.InBudget(mustPrincipal(c))
	if !ok {
		return notFound(c)
	}
	tree, err := h.service.Undo(c.Context(), scope.ID, mustPrincipal(c).UserID)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(tree)
}

func (h *Handler) Redo(c fiber.Ctx) error {
	scope, ok := access.InBudget(mustPrincipal(c))
	if !ok {
		return notFound(c)
	}
	tree, err := h.service.Redo(c.Context(), scope.ID, mustPrincipal(c).UserID)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(tree)
}

func (h *Handler) Checkout(c fiber.Ctx) error {
	scope, ok := access.InBudget(mustPrincipal(c))
	if !ok {
		return notFound(c)
	}
	var request CheckoutRequest
	if err := c.Bind().Body(&request); err != nil {
		return httperror.Write(
			c,
			fiber.StatusUnprocessableEntity,
			"invalid_input",
			"Data undo tidak valid.",
		)
	}
	tree, err := h.service.Checkout(c.Context(), scope.ID, mustPrincipal(c).UserID, request.NodeID)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(tree)
}

func (h *Handler) writeError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrConflict):
		return httperror.Write(c, fiber.StatusConflict, "undo_conflict",
			"Tidak ada langkah yang bisa dilakukan.")
	case errors.Is(err, ErrNotFound):
		return httperror.Write(c, fiber.StatusConflict, "undo_conflict",
			"Langkah riwayat tidak ditemukan.")
	default:
		return h.internal(c, "undo request failed", err)
	}
}

func (h *Handler) internal(c fiber.Ctx, message string, err error) error {
	log.ForRequest(h.log, c.RequestID()).Errorw(message, "error", err)
	return httperror.Write(c, fiber.StatusInternalServerError, "internal",
		"Gagal memproses riwayat.")
}

func mustPrincipal(c fiber.Ctx) access.Principal {
	principal, _ := access.From(c)
	return principal
}

func notFound(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusNotFound, "not_found", "Anggaran tidak ditemukan.")
}
