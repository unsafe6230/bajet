package auth

import (
	"errors"
	"net/url"
	"strings"

	"bajet/internal/pkg/log"
	"bajet/internal/platform/httperror"

	"github.com/gofiber/fiber/v3"
)

func (h *Handler) Register(c fiber.Ctx) error {
	var request RegisterRequest
	if err := c.Bind().Body(&request); err != nil {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Format permintaan tidak dikenali.",
		)
	}
	session, err := h.service.Register(c.Context(), request, c.IP())
	if err != nil {
		return h.writeError(c, err)
	}
	if err := h.sessions.Start(c, session); err != nil {
		return h.internal(c, "start session after register failed", err)
	}
	return c.Status(fiber.StatusCreated).JSON(LoginResponse{User: summary(session)})
}

func (h *Handler) OAuthBegin(c fiber.Ctx) error {
	if h.oauth == nil {
		return httperror.Write(
			c,
			fiber.StatusNotFound,
			"provider_unavailable",
			ErrProviderUnavailable.Error(),
		)
	}
	begin, err := h.service.BeginOAuth(c.Context(), c.Params("provider"))
	if err != nil {
		return h.writeError(c, err)
	}
	if err := h.oauth.Save(c, begin.Provider, begin.State, begin.Session); err != nil {
		return h.internal(c, "save oauth state failed", err)
	}
	return c.Redirect().Status(fiber.StatusFound).To(begin.URL)
}

func (h *Handler) OAuthCallback(c fiber.Ctx) error {
	if h.oauth == nil {
		return h.oauthFailure(c, ErrProviderUnavailable)
	}
	provider := strings.ToLower(strings.TrimSpace(c.Params("provider")))
	params := callbackParams(c)
	rawSession, err := h.oauth.Take(c, provider, params.Get("state"))
	if err != nil {
		return h.oauthFailure(c, ErrOAuthState)
	}
	session, err := h.service.CompleteOAuth(c.Context(), provider, rawSession, params, c.IP())
	if err != nil {
		return h.oauthFailure(c, err)
	}
	if err := h.sessions.Start(c, session); err != nil {
		log.ForRequest(h.log, c.RequestID()).
			Errorw("start session after oauth failed", "error", err)
		return h.oauthFailure(c, ErrOAuthFailed)
	}
	return c.Redirect().Status(fiber.StatusFound).To(h.baseURL + "/#/")
}

func callbackParams(c fiber.Ctx) url.Values {
	params := url.Values{}
	for key, value := range c.Request().URI().QueryArgs().All() {
		params.Add(string(key), string(value))
	}
	if c.Method() == fiber.MethodPost {
		parsed, err := url.ParseQuery(string(c.Body()))
		if err == nil {
			for key, values := range parsed {
				for _, value := range values {
					params.Add(key, value)
				}
			}
		}
	}
	return params
}

func (h *Handler) oauthFailure(c fiber.Ctx, err error) error {
	if errors.Is(err, ErrOAuthFailed) || errors.Is(err, ErrProviderUnavailable) {
		log.ForRequest(h.log, c.RequestID()).Warnw("oauth callback failed", "error", err)
	}
	target := h.baseURL + "/#/login?oauth_error=" + url.QueryEscape(oauthErrorCode(err))
	return c.Redirect().Status(fiber.StatusFound).To(target)
}

func oauthErrorCode(err error) string {
	switch {
	case errors.Is(err, ErrRegistrationClosed):
		return "registration_closed"
	case errors.Is(err, ErrAccountInactive):
		return "account_inactive"
	case errors.Is(err, ErrProviderUnavailable):
		return "provider_unavailable"
	case errors.Is(err, ErrOAuthState):
		return "invalid_state"
	default:
		return "oauth_failed"
	}
}
