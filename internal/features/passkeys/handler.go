package passkeys

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"bajet/internal/pkg/log"
	"bajet/internal/platform/access"
	"bajet/internal/platform/httperror"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/gofiber/fiber/v3"
)

const (
	ceremonyRegister = "register"
	ceremonyLogin    = "login"
)

// Sessions signs a verified passkey assertion in; the composition root owns the
// cookie, so this slice never imports the session middleware.
type Sessions interface {
	StartPasskey(c fiber.Ctx, publicID string) error
}

// Ceremonies keeps the WebAuthn challenge between begin and finish.
type Ceremonies interface {
	Save(c fiber.Ctx, kind, actor string, payload []byte) error
	Take(c fiber.Ctx, kind, actor string) ([]byte, error)
}

type Handler struct {
	service    *Service
	webAuthn   *webauthn.WebAuthn
	sessions   Sessions
	ceremonies Ceremonies
	log        *log.Logger
	now        func() time.Time
}

func NewHandler(
	service *Service,
	webAuthn *webauthn.WebAuthn,
	sessions Sessions,
	ceremonies Ceremonies,
	logger *log.Logger,
	now func() time.Time,
) *Handler {
	return &Handler{
		service:    service,
		webAuthn:   webAuthn,
		sessions:   sessions,
		ceremonies: ceremonies,
		log:        logger.Scope("passkeys"),
		now:        now,
	}
}

type ceremony struct {
	Kind      string               `json:"kind"`
	Actor     string               `json:"actor,omitempty"`
	Session   webauthn.SessionData `json:"session"`
	CreatedAt int64                `json:"created_at"`
}

func (h *Handler) saveCeremony(
	c fiber.Ctx,
	kind, actor string,
	session *webauthn.SessionData,
) error {
	payload, err := json.Marshal(ceremony{
		Kind: kind, Actor: actor, Session: *session, CreatedAt: h.now().Unix(),
	})
	if err != nil {
		return err
	}
	return h.ceremonies.Save(c, kind, actor, payload)
}

func (h *Handler) takeCeremony(c fiber.Ctx, kind, actor string) (ceremony, error) {
	raw, err := h.ceremonies.Take(c, kind, actor)
	if err != nil || len(raw) == 0 {
		return ceremony{}, ErrCeremony
	}
	var stored ceremony
	if err := json.Unmarshal(raw, &stored); err != nil {
		return ceremony{}, ErrCeremony
	}
	expires := time.Unix(stored.CreatedAt, 0).Add(ceremonyTTL * time.Second)
	if stored.Kind != kind || stored.Actor != actor || h.now().After(expires) {
		return ceremony{}, ErrCeremony
	}
	return stored, nil
}

func (h *Handler) BeginRegistration(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return unauthorized(c)
	}
	user, err := h.service.User(c.Context(), principal.PublicID)
	if err != nil {
		return h.writeError(c, err)
	}
	credentials := user.WebAuthnCredentials()
	options, session, err := h.webAuthn.BeginMediatedRegistration(
		user,
		protocol.MediationDefault,
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementPreferred,
			UserVerification: protocol.VerificationRequired,
		}),
		webauthn.WithExclusions(webauthn.Credentials(credentials).CredentialDescriptors()),
	)
	if err != nil {
		return h.internal(c, "begin passkey registration failed", err)
	}
	if err := h.saveCeremony(c, ceremonyRegister, principal.PublicID, session); err != nil {
		return h.internal(c, "save passkey ceremony failed", err)
	}
	return c.JSON(options)
}

func (h *Handler) FinishRegistration(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return unauthorized(c)
	}
	stored, err := h.takeCeremony(c, ceremonyRegister, principal.PublicID)
	if err != nil {
		return h.writeError(c, err)
	}
	var request RegisterRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Data passkey tidak dikenali.",
		)
	}
	user, err := h.service.User(c.Context(), principal.PublicID)
	if err != nil {
		return h.writeError(c, err)
	}
	httpRequest, err := fiberRequest(c)
	if err != nil {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Data passkey tidak dikenali.",
		)
	}
	credential, err := h.webAuthn.FinishRegistration(user, stored.Session, httpRequest)
	if err != nil {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"passkey_failed",
			"Passkey tidak bisa diverifikasi.",
		)
	}
	if !credential.Flags.UserVerified {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"passkey_failed",
			"Passkey harus memverifikasi pengguna.",
		)
	}
	if err := h.service.Save(
		c.Context(),
		principal.PublicID,
		request.Name,
		credential,
	); err != nil {
		return h.writeError(c, err)
	}
	items, err := h.service.List(c.Context(), principal.PublicID)
	if err != nil {
		return h.internal(c, "list passkeys after save failed", err)
	}
	return c.Status(fiber.StatusCreated).JSON(ListResponse{Items: items})
}

func (h *Handler) BeginLogin(c fiber.Ctx) error {
	options, session, err := h.webAuthn.BeginDiscoverableMediatedLogin(
		protocol.MediationDefault,
		webauthn.WithUserVerification(protocol.VerificationRequired),
	)
	if err != nil {
		return h.internal(c, "begin passkey login failed", err)
	}
	if err := h.saveCeremony(c, ceremonyLogin, "", session); err != nil {
		return h.internal(c, "save passkey ceremony failed", err)
	}
	return c.JSON(options)
}

func (h *Handler) FinishLogin(c fiber.Ctx) error {
	stored, err := h.takeCeremony(c, ceremonyLogin, "")
	if err != nil {
		return h.writeError(c, err)
	}
	httpRequest, err := fiberRequest(c)
	if err != nil {
		return httperror.Write(
			c,
			fiber.StatusBadRequest,
			"invalid_input",
			"Data passkey tidak dikenali.",
		)
	}
	user, credential, err := h.webAuthn.FinishPasskeyLogin(
		resolveUser(c.Context(), h.service),
		stored.Session,
		httpRequest,
	)
	if err != nil {
		return httperror.Write(
			c,
			fiber.StatusUnauthorized,
			"invalid_credentials",
			"Passkey tidak bisa diverifikasi.",
		)
	}
	if !credential.Flags.UserVerified {
		return httperror.Write(
			c,
			fiber.StatusUnauthorized,
			"invalid_credentials",
			"Passkey harus memverifikasi pengguna.",
		)
	}
	resolved, ok := user.(*webAuthnUser)
	if !ok {
		return h.internal(c, "passkey user type mismatch", errors.New("unexpected user type"))
	}
	if err := h.service.Touch(c.Context(), resolved.user.PublicID, credential.ID); err != nil {
		return h.internal(c, "touch passkey failed", err)
	}
	if err := h.sessions.StartPasskey(c, resolved.user.PublicID); err != nil {
		return h.internal(c, "start session after passkey failed", err)
	}
	return c.JSON(LoginResponse{OK: true})
}

func (h *Handler) List(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return unauthorized(c)
	}
	items, err := h.service.List(c.Context(), principal.PublicID)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(ListResponse{Items: items})
}

func (h *Handler) Delete(c fiber.Ctx) error {
	principal, ok := access.From(c)
	if !ok {
		return unauthorized(c)
	}
	if err := h.service.Delete(
		c.Context(),
		principal.PublicID,
		c.Params("credentialID"),
	); err != nil {
		return h.writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) writeError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrUserAbsent), errors.Is(err, ErrNotFound):
		return httperror.Write(c, fiber.StatusNotFound, "not_found", "Passkey tidak ditemukan.")
	case errors.Is(err, ErrConflict):
		return httperror.Write(
			c,
			fiber.StatusConflict,
			"passkey_conflict",
			"Passkey sudah terdaftar.",
		)
	case errors.Is(err, ErrCeremony):
		return httperror.Write(
			c,
			fiber.StatusUnprocessableEntity,
			"passkey_expired",
			ErrCeremony.Error(),
		)
	case errors.Is(err, ErrInvalid):
		return httperror.Write(c, fiber.StatusBadRequest, "invalid_input", ErrInvalid.Error())
	default:
		return h.internal(c, "passkey request failed", err)
	}
}

func (h *Handler) internal(c fiber.Ctx, message string, err error) error {
	log.ForRequest(h.log, c.RequestID()).Errorw(message, "error", err)
	return httperror.Write(
		c,
		fiber.StatusInternalServerError,
		"internal",
		"Gagal memproses passkey.",
	)
}

func unauthorized(c fiber.Ctx) error {
	return httperror.Write(c, fiber.StatusUnauthorized, "unauthorized", "Sesi tidak ditemukan.")
}

// fiberRequest rebuilds the *http.Request WebAuthn parses. The origin is the
// application's own host, which is what the browser signed.
func fiberRequest(c fiber.Ctx) (*http.Request, error) {
	host := c.Hostname()
	if host == "" {
		host = "localhost"
	}
	request, err := http.NewRequestWithContext(
		c.Context(),
		c.Method(),
		"http://"+host+string(c.Request().URI().RequestURI()),
		bytes.NewReader(c.Body()),
	)
	if err != nil {
		return nil, fmt.Errorf("build webauthn request: %w", err)
	}
	for key, value := range c.Request().Header.All() {
		request.Header.Add(string(key), string(value))
	}
	request.Host = host
	if strings.TrimSpace(request.Header.Get("Content-Type")) == "" {
		request.Header.Set("Content-Type", "application/json")
	}
	return request, nil
}
