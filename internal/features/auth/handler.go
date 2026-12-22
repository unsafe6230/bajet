package auth

import (
	"context"
	"errors"
	"strings"

	"bajet/internal/pkg/log"
	"bajet/internal/platform/httperror"

	"github.com/gofiber/fiber/v3"
)

// Sessions is the cookie boundary the composition root owns.
type Sessions interface {
	Start(c fiber.Ctx, session Session) error
	End(c fiber.Ctx) error
}

type Handler struct {
	service  *Service
	sessions Sessions
	devices  DeviceIssuer
	oauth    OAuthStates
	baseURL  string
	log      *log.Logger
}

// OAuthStates keeps the provider session and state between begin and callback.
type OAuthStates interface {
	Save(c fiber.Ctx, provider, state, session string) error
	Take(c fiber.Ctx, provider, state string) (string, error)
}

// DeviceIssuer mirrors apitoken.Service without importing the slice.
type DeviceIssuer interface {
	IssuePasswordLogin(ctx context.Context, userID int64, platform string) (string, error)
}

func NewHandler(service *Service, sessions Sessions, logger *log.Logger) *Handler {
	return &Handler{service: service, sessions: sessions, log: logger.Scope("auth")}
}

// WithDevices lets a native platform login receive its device token instead of
// a cookie. Without it, a native request is rejected.
func (h *Handler) WithDevices(devices DeviceIssuer) *Handler {
	h.devices = devices
	return h
}

func (h *Handler) WithOAuth(states OAuthStates, baseURL string) *Handler {
	h.oauth = states
	h.baseURL = strings.TrimRight(baseURL, "/")
	return h
}

func (h *Handler) Login(c fiber.Ctx) error {
	var request LoginRequest
	if err := c.Bind().Body(&request); err != nil {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Format permintaan tidak dikenali.",
		)
	}
	session, err := h.service.LoginFrom(c.Context(), request.Username, request.Password, c.IP())
	if err != nil {
		return h.writeError(c, err)
	}
	response := LoginResponse{User: summary(session)}
	platform := strings.TrimSpace(request.Platform)
	if platform != "" && platform != PlatformWeb {
		if h.devices == nil {
			return httperror.Write(
				c,
				fiber.StatusBadRequest,
				"invalid_input",
				"Login perangkat belum tersedia.",
			)
		}
		token, err := h.devices.IssuePasswordLogin(c.Context(), session.UserID, platform)
		if err != nil {
			return h.internal(c, "issue device token failed", err)
		}
		response.Token = token
		return c.JSON(response)
	}
	if err := h.sessions.Start(c, session); err != nil {
		return h.internal(c, "start session failed", err)
	}
	return c.JSON(response)
}

// Logout removes the server-side record, not just the browser cookie.
func (h *Handler) Logout(c fiber.Ctx) error {
	if err := h.sessions.End(c); err != nil {
		return h.internal(c, "end session failed", err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) writeError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrUsernameTaken):
		return httperror.Write(c, fiber.StatusConflict, "username_taken", err.Error())
	case errors.Is(err, ErrRegistrationClosed):
		return httperror.Write(c, fiber.StatusForbidden, "registration_closed", err.Error())
	case errors.Is(err, ErrProviderUnavailable):
		return httperror.Write(c, fiber.StatusNotFound, "provider_unavailable", err.Error())
	case errors.Is(err, ErrAccountLocked):
		return httperror.Write(c, fiber.StatusLocked, "account_locked", err.Error())
	case errors.Is(err, ErrAccountInactive):
		return httperror.Write(c, fiber.StatusForbidden, "account_inactive", err.Error())
	case errors.Is(err, ErrInvalidCredentials):
		return httperror.Write(c, fiber.StatusUnauthorized, "invalid_credentials", err.Error())
	case errors.Is(err, ErrInvalidInput):
		return httperror.Write(c, fiber.StatusBadRequest, "invalid_input", err.Error())
	default:
		return h.internal(c, "login failed", err)
	}
}

func (h *Handler) internal(c fiber.Ctx, message string, err error) error {
	log.ForRequest(h.log, c.RequestID()).Errorw(message, "error", err)
	return httperror.Write(
		c,
		fiber.StatusInternalServerError,
		"internal",
		"Gagal memproses permintaan.",
	)
}

func summary(session Session) UserSummary {
	return UserSummary{
		PublicID:    session.PublicID,
		Username:    session.Username,
		DisplayName: session.DisplayName,
		Locale:      session.Locale,
		IsAdmin:     session.IsAdmin,
	}
}
