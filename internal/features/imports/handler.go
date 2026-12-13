package imports

import (
	"errors"
	"io"
	"net/url"
	"strconv"
	"strings"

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
	return &Handler{service: service, log: logger.Scope("imports.http")}
}

func (h *Handler) Upload(c fiber.Ctx) error {
	principal := principal(c)
	scope, ok := access.InBudget(principal)
	if !ok {
		return notFound(c)
	}
	file, err := c.FormFile("file")
	if err != nil {
		return badInput(c)
	}
	handle, err := file.Open()
	if err != nil {
		return badInput(c)
	}
	defer func() { _ = handle.Close() }()
	data, err := io.ReadAll(handle)
	if err != nil {
		return badInput(c)
	}
	created, err := h.service.Upload(c.Context(), principal.UserID, scope.ID, UploadInput{
		Reader: data, Filename: file.Filename, Size: file.Size,
		AccountID: c.FormValue("account_id"), Password: c.FormValue("password"),
	})
	if err != nil {
		return h.writeError(c, err)
	}
	return c.Status(fiber.StatusAccepted).JSON(UploadResponse{
		ID: created.PublicID, Status: created.Status,
	})
}

func (h *Handler) List(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	items, page, err := h.service.List(
		c.Context(), scope.ID, c.Query("status"),
		queryInt(c, "page"), queryInt(c, "per_page"),
	)
	if err != nil {
		return h.writeError(c, err)
	}
	responses := make([]ImportResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, item.Response())
	}
	return c.JSON(ImportListResponse{Items: responses, Page: page})
}

func (h *Handler) Get(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	item, err := h.service.Get(c.Context(), scope.ID, c.Params("id"))
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(item.Response())
}

func (h *Handler) Rows(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	query := RowQuery{Status: c.Query("status")}
	if raw := strings.TrimSpace(c.Query("duplicate")); raw != "" {
		value := raw == "1" || strings.EqualFold(raw, "true")
		query.Duplicate = &value
	}
	items, page, err := h.service.Rows(
		c.Context(), scope.ID, c.Params("id"), query,
		queryInt(c, "page"), queryInt(c, "per_page"),
	)
	if err != nil {
		return h.writeError(c, err)
	}
	responses := make([]RowResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, item.Response())
	}
	return c.JSON(RowListResponse{Items: responses, Page: page})
}

func (h *Handler) UpdateRows(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	var request RowUpdateRequest
	if err := c.Bind().Body(&request); err != nil {
		return badInput(c)
	}
	item, err := h.service.UpdateRows(c.Context(), scope.ID, c.Params("id"), request)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(item.Response())
}

func (h *Handler) Commit(c fiber.Ctx) error {
	principal := principal(c)
	scope, ok := access.InBudget(principal)
	if !ok {
		return notFound(c)
	}
	request := CommitRequest{}
	if len(c.Body()) > 0 {
		if err := c.Bind().Body(&request); err != nil {
			return badInput(c)
		}
	}
	result, err := h.service.Commit(
		c.Context(), principal.UserID, scope.ID, c.Params("id"), request.CommitPending,
	)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(result)
}

func (h *Handler) Retry(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	request := RetryRequest{}
	if len(c.Body()) > 0 {
		if err := c.Bind().Body(&request); err != nil {
			return badInput(c)
		}
	}
	item, err := h.service.Retry(
		c.Context(), scope.ID, c.Params("id"), request.Bank, request.Password,
	)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.Status(fiber.StatusAccepted).JSON(UploadResponse{
		ID: item.PublicID, Status: item.Status,
	})
}

func (h *Handler) Delete(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	if err := h.service.Delete(c.Context(), scope.ID, c.Params("id")); err != nil {
		return h.writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) Attachments(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	items, page, err := h.service.Attachments(
		c.Context(), scope.ID, queryInt(c, "page"), queryInt(c, "per_page"),
	)
	if err != nil {
		return h.writeError(c, err)
	}
	responses := make([]AttachmentResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, item.Response())
	}
	return c.JSON(AttachmentListResponse{Items: responses, Page: page})
}

func (h *Handler) File(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	attachment, err := h.service.Attachment(c.Context(), scope.ID, c.Params("id"))
	if err != nil {
		if errors.Is(err, ErrAttachmentGone) {
			return httperror.Write(c, fiber.StatusGone, codeFileGone,
				"Berkas lampiran sudah tidak ada.")
		}
		return h.writeError(c, err)
	}
	path, err := h.service.FilePath(c.Context(), scope.ID, c.Params("id"))
	if err != nil {
		return h.writeError(c, err)
	}
	c.Set(fiber.HeaderContentType, "application/pdf")
	c.Set(fiber.HeaderContentDisposition, "inline; filename=\""+sanitize(attachment.Filename)+"\"")
	return c.SendFile(path)
}

func (h *Handler) DeleteAttachment(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	if err := h.service.DeleteAttachment(c.Context(), scope.ID, c.Params("id")); err != nil {
		return h.writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

type deleteAttachmentsRequest struct {
	All bool `json:"all"`
}

func (h *Handler) DeleteAttachments(c fiber.Ctx) error {
	scope, ok := access.InBudget(principal(c))
	if !ok {
		return notFound(c)
	}
	ids := strings.TrimSpace(c.Query("ids"))
	if ids != "" {
		if err := h.service.DeleteAttachments(
			c.Context(), scope.ID, splitIDs(ids),
		); err != nil {
			return h.writeError(c, err)
		}
		return c.SendStatus(fiber.StatusNoContent)
	}
	request := deleteAttachmentsRequest{}
	if len(c.Body()) > 0 {
		if err := c.Bind().Body(&request); err != nil {
			return badInput(c)
		}
	}
	if request.All {
		if err := h.service.DeleteAllAttachments(c.Context(), scope.ID); err != nil {
			return h.writeError(c, err)
		}
		return c.SendStatus(fiber.StatusNoContent)
	}
	return badInput(c)
}

func splitIDs(raw string) []string {
	parts := strings.Split(raw, ",")
	ids := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			ids = append(ids, trimmed)
		}
	}
	return ids
}

func sanitize(value string) string {
	value = strings.ReplaceAll(value, "\"", "")
	value = strings.ReplaceAll(value, "\n", " ")
	return url.PathEscape(value)
}

func (h *Handler) writeError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrAttachmentGone):
		return notFound(c)
	case errors.Is(err, ErrFileGone):
		return httperror.Write(
			c,
			fiber.StatusGone,
			codeFileGone,
			"Berkas lampiran sudah tidak ada.",
		)
	case errors.Is(err, ErrFileTooLarge):
		return httperror.Write(c, fiber.StatusRequestEntityTooLarge, codeFileTooLarge,
			"Berkas melebihi 16 MB.")
	case errors.Is(err, ErrUnsupportedType):
		return httperror.Write(c, fiber.StatusBadRequest, codeUnsupportedType,
			"Hanya berkas PDF yang bisa diunggah.")
	case errors.Is(err, ErrPasswordRequired):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, codePasswordRequired,
			"Berkas PDF memerlukan kata sandi.")
	case errors.Is(err, ErrPasswordIncorrect):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, codePasswordIncorrect,
			"Kata sandi berkas PDF salah.")
	case errors.Is(err, ErrAccountNotFound):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "account_not_found",
			"Rekening tidak ditemukan.")
	case errors.Is(err, ErrCategoryNotFound):
		return httperror.Write(c, fiber.StatusUnprocessableEntity, "category_not_found",
			"Pos tidak ditemukan.")
	case errors.Is(err, ErrAlreadyCommitted):
		return httperror.Write(c, fiber.StatusConflict, codeAlreadyCommitted,
			"Impor sudah diselesaikan.")
	case errors.Is(err, ErrNotReady):
		return httperror.Write(c, fiber.StatusConflict, codeNotReady,
			"Impor belum siap untuk langkah ini.")
	case errors.Is(err, ErrInvalidRowStatus), errors.Is(err, ErrInvalid):
		return badInput(c)
	default:
		return h.internal(c, "import request failed", err)
	}
}

func (h *Handler) internal(c fiber.Ctx, message string, err error) error {
	log.ForRequest(h.log, c.RequestID()).Errorw(message, "error", err)
	return httperror.Write(c, fiber.StatusInternalServerError, "internal",
		"Gagal memproses impor.")
}

func principal(c fiber.Ctx) access.Principal {
	value, _ := access.From(c)
	return value
}

func notFound(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusNotFound, "not_found", "Impor tidak ditemukan.")
}

func badInput(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusUnprocessableEntity, "invalid_input",
		"Data impor tidak valid.")
}

func queryInt(c fiber.Ctx, name string) int {
	value, err := strconv.Atoi(c.Query(name))
	if err != nil {
		return 0
	}
	return value
}
