package apitoken

import (
	"context"
	"strings"
	"time"

	"bajet/internal/features/audit"
	"bajet/internal/pkg/publicid"
)

// CreatePairing makes a one-time six-digit code. A newer code for the same
// (user, platform) cancels the older one, so only one code is ever live.
func (s *Service) CreatePairing(
	ctx context.Context,
	userID int64,
	request PairingRequest,
) (PairingCreatedResponse, error) {
	if _, ok := platforms[request.Platform]; !ok {
		return PairingCreatedResponse{}, ErrInvalidClient
	}
	scopes, err := normalizeScopes(request.Platform, request.Scopes)
	if err != nil {
		return PairingCreatedResponse{}, err
	}
	if s.budgets == nil {
		return PairingCreatedResponse{}, ErrBudgetRequired
	}
	budget, err := s.budgets.ResolveBudget(ctx, userID)
	if err != nil {
		return PairingCreatedResponse{}, ErrBudgetRequired
	}
	label := strings.TrimSpace(request.Label)
	if label == "" {
		label = defaultLabel(request.Platform)
	}
	if len(label) > 80 {
		return PairingCreatedResponse{}, ErrInvalidName
	}
	code, err := newPairingCode()
	if err != nil {
		return PairingCreatedResponse{}, err
	}
	id, err := publicid.New()
	if err != nil {
		return PairingCreatedResponse{}, err
	}
	now := s.now().UTC()
	if err := s.repo.DeleteActivePairings(ctx, userID, request.Platform); err != nil {
		return PairingCreatedResponse{}, err
	}
	expires := now.Add(pairingTTL * time.Second)
	pairing, err := s.repo.CreatePairing(ctx, Pairing{
		PublicID:  id,
		UserID:    userID,
		BudgetID:  budget.ID,
		Platform:  request.Platform,
		Label:     label,
		Scopes:    scopes,
		ExpiresAt: expires,
		CreatedAt: now,
	}, hashPairingCode(code))
	if err != nil {
		return PairingCreatedResponse{}, err
	}
	return PairingCreatedResponse{
		Code:      code,
		ExpiresAt: pairing.ExpiresAt.UTC().Format(time.RFC3339),
		Scopes:    pairing.Scopes,
	}, nil
}

// Claim exchanges a pairing code for a device token. Every failure after the
// rate check answers the same 401 for an unknown code, so a caller cannot probe
// which codes exist.
func (s *Service) Claim(
	ctx context.Context,
	request ClaimRequest,
	ip string,
) (ClaimResponse, error) {
	if !s.limiter.allow(ip) {
		return ClaimResponse{}, ErrPairingLocked
	}
	code := strings.TrimSpace(request.Code)
	if len(code) != pairingCodeDigits || !digitsOnly(code) {
		return ClaimResponse{}, ErrInvalidCode
	}
	pairing, err := s.repo.FindPairingByHash(ctx, hashPairingCode(code))
	if err != nil {
		return ClaimResponse{}, ErrInvalidCode
	}
	if err := s.repo.BumpPairingAttempts(ctx, pairing.ID); err != nil {
		return ClaimResponse{}, err
	}
	if pairing.ConsumedAt != nil {
		return ClaimResponse{}, ErrInvalidCode
	}
	now := s.now().UTC()
	if !now.Before(pairing.ExpiresAt) {
		return ClaimResponse{}, ErrPairingExpired
	}
	name := strings.TrimSpace(request.DeviceName)
	if name == "" {
		name = pairing.Label
	}
	if len(name) > 80 {
		name = name[:80]
	}
	created, err := s.issue(
		ctx, pairing.UserID, name, name, pairing.Platform, pairing.Scopes, nil,
	)
	if err != nil {
		return ClaimResponse{}, err
	}
	consumed, err := s.repo.MarkPairingConsumed(ctx, pairing.ID, now)
	if err != nil {
		return ClaimResponse{}, err
	}
	if !consumed {
		return ClaimResponse{}, ErrInvalidCode
	}
	identity, err := s.repo.PairingIdentity(ctx, pairing.UserID, pairing.BudgetID)
	if err != nil {
		return ClaimResponse{}, err
	}
	s.record(ctx, audit.Event{
		BudgetID:      &pairing.BudgetID,
		ActorUserID:   &pairing.UserID,
		DeviceTokenID: &created.Device.ID,
		Action:        audit.ActionPaired,
		Target:        created.Device.PublicID,
		IP:            ip,
		Detail:        map[string]any{"platform": pairing.Platform},
	})
	return ClaimResponse{
		Token: created.Token,
		User: PairingUserResponse{
			PublicID: identity.UserPublicID, Username: identity.Username,
			DisplayName: identity.DisplayName,
		},
		Budget: PairingBudgetResponse{
			PublicID: identity.BudgetPublicID, Name: identity.BudgetName,
		},
		Scopes: created.Device.Scopes,
		Device: toResponse(created.Device),
	}, nil
}

func (s *Service) ListPairings(ctx context.Context, userID int64) ([]Pairing, error) {
	return s.repo.ListPairings(ctx, userID, s.now().UTC())
}

func (s *Service) CancelPairing(ctx context.Context, userID int64, publicID string) error {
	if strings.TrimSpace(publicID) == "" {
		return ErrNotFound
	}
	return s.repo.DeletePairing(ctx, userID, publicID)
}

func digitsOnly(value string) bool {
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

func defaultLabel(platform string) string {
	switch platform {
	case PlatformDesktop:
		return "Desktop"
	case PlatformMobile:
		return "Ponsel"
	case PlatformCLI:
		return "CLI"
	default:
		return "Peramban"
	}
}
