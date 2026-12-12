package passkeys

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/fxamacker/cbor/v2"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

const (
	ceremonyRPID   = "localhost"
	ceremonyOrigin = "http://localhost"
)

const (
	flagUserPresent  byte = 0x01
	flagUserVerified byte = 0x04
	flagAttested     byte = 0x40
)

// softwareAuthenticator produces the responses a hardware authenticator would,
// so the whole ceremony runs without a browser or a device.
type softwareAuthenticator struct {
	credentialID []byte
	key          *ecdsa.PrivateKey
	userHandle   []byte
	signCount    uint32
}

func newSoftwareAuthenticator(t *testing.T) *softwareAuthenticator {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	return &softwareAuthenticator{
		credentialID: []byte("fixture-credential-0001"),
		key:          key,
		userHandle:   []byte("usr_budi"),
	}
}

func (a *softwareAuthenticator) coseKey(t *testing.T) []byte {
	t.Helper()
	point, err := a.key.PublicKey.Bytes()
	if err != nil {
		t.Fatalf("encode public key: %v", err)
	}
	coordinates := map[int]any{
		1:  2,
		3:  -7,
		-1: 1,
		-2: point[1:33],
		-3: point[33:],
	}
	encoded, err := cbor.Marshal(coordinates)
	if err != nil {
		t.Fatalf("encode cose key: %v", err)
	}
	return encoded
}

func authenticatorData(t *testing.T, flags byte, counter uint32, attested []byte) []byte {
	t.Helper()
	hash := sha256.Sum256([]byte(ceremonyRPID))
	data := make([]byte, 0, 37+len(attested))
	data = append(data, hash[:]...)
	data = append(data, flags)
	data = binary.BigEndian.AppendUint32(data, counter)
	return append(data, attested...)
}

func clientData(t *testing.T, ceremony, challenge string) []byte {
	t.Helper()
	encoded, err := json.Marshal(map[string]any{
		"type":        ceremony,
		"challenge":   challenge,
		"origin":      ceremonyOrigin,
		"crossOrigin": false,
	})
	if err != nil {
		t.Fatalf("encode client data: %v", err)
	}
	return encoded
}

func (a *softwareAuthenticator) registrationBody(t *testing.T, challenge string) []byte {
	t.Helper()
	attested := make([]byte, 16, 16+2+len(a.credentialID)+64)
	attested = binary.BigEndian.AppendUint16(attested, uint16(len(a.credentialID)))
	attested = append(attested, a.credentialID...)
	attested = append(attested, a.coseKey(t)...)
	data := authenticatorData(t, flagUserPresent|flagUserVerified|flagAttested, 0, attested)
	object, err := cbor.Marshal(map[string]any{
		"fmt":      "none",
		"attStmt":  map[string]any{},
		"authData": data,
	})
	if err != nil {
		t.Fatalf("encode attestation object: %v", err)
	}
	return marshal(t, map[string]any{
		"id":    encodeID(a.credentialID),
		"rawId": encodeID(a.credentialID),
		"type":  "public-key",
		"response": map[string]any{
			"clientDataJSON":    encodeID(clientData(t, "webauthn.create", challenge)),
			"attestationObject": encodeID(object),
		},
		"clientExtensionResults": map[string]any{},
	})
}

func (a *softwareAuthenticator) assertionBody(t *testing.T, challenge string) []byte {
	t.Helper()
	a.signCount++
	collected := clientData(t, "webauthn.get", challenge)
	data := authenticatorData(t, flagUserPresent|flagUserVerified, a.signCount, nil)
	collectedHash := sha256.Sum256(collected)
	digest := sha256.Sum256(append(append([]byte(nil), data...), collectedHash[:]...))
	signature, err := ecdsa.SignASN1(rand.Reader, a.key, digest[:])
	if err != nil {
		t.Fatalf("sign assertion: %v", err)
	}
	return marshal(t, map[string]any{
		"id":    encodeID(a.credentialID),
		"rawId": encodeID(a.credentialID),
		"type":  "public-key",
		"response": map[string]any{
			"clientDataJSON":    encodeID(collected),
			"authenticatorData": encodeID(data),
			"signature":         encodeID(signature),
			"userHandle":        encodeID(a.userHandle),
		},
		"clientExtensionResults": map[string]any{},
	})
}

func marshal(t *testing.T, value any) []byte {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode response: %v", err)
	}
	return encoded
}

func ceremonyRequest(t *testing.T, body []byte) *http.Request {
	t.Helper()
	request, err := http.NewRequest(
		http.MethodPost,
		ceremonyOrigin+"/api/v1/auth/passkeys/finish",
		strings.NewReader(string(body)),
	)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	request.Header.Set("Content-Type", "application/json")
	return request
}

func ceremonyRelyingParty(t *testing.T) *webauthn.WebAuthn {
	t.Helper()
	relyingParty, err := webauthn.New(&webauthn.Config{
		RPID:          ceremonyRPID,
		RPDisplayName: "Bajet",
		RPOrigins:     []string{ceremonyOrigin},
	})
	if err != nil {
		t.Fatalf("webauthn config: %v", err)
	}
	return relyingParty
}

func TestRegistrationAndDiscoverableLoginRunEndToEnd(t *testing.T) {
	ctx := context.Background()
	service := newTestService()
	relyingParty := ceremonyRelyingParty(t)
	device := newSoftwareAuthenticator(t)

	user, err := service.User(ctx, "usr_budi")
	if err != nil {
		t.Fatalf("user: %v", err)
	}
	_, session, err := relyingParty.BeginRegistration(
		user,
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			UserVerification: protocol.VerificationRequired,
		}),
	)
	if err != nil {
		t.Fatalf("begin registration: %v", err)
	}
	credential, err := relyingParty.FinishRegistration(
		user,
		*session,
		ceremonyRequest(t, device.registrationBody(t, session.Challenge)),
	)
	if err != nil {
		t.Fatalf("finish registration: %v", err)
	}
	if !credential.Flags.UserVerified {
		t.Fatal("fixture credential was not user verified")
	}
	if err := service.Save(ctx, "usr_budi", "Laptop", credential); err != nil {
		t.Fatalf("save: %v", err)
	}

	_, loginSession, err := relyingParty.BeginDiscoverableMediatedLogin(
		protocol.MediationDefault,
		webauthn.WithUserVerification(protocol.VerificationRequired),
	)
	if err != nil {
		t.Fatalf("begin login: %v", err)
	}
	resolved, asserted, err := relyingParty.FinishPasskeyLogin(
		resolveUser(ctx, service),
		*loginSession,
		ceremonyRequest(t, device.assertionBody(t, loginSession.Challenge)),
	)
	if err != nil {
		t.Fatalf("finish login: %v", err)
	}
	owner, ok := resolved.(*webAuthnUser)
	if !ok || owner.user.PublicID != "usr_budi" {
		t.Fatalf("resolved user=%+v", resolved)
	}
	if err := service.Touch(ctx, "usr_budi", asserted.ID); err != nil {
		t.Fatalf("touch: %v", err)
	}
	items, err := service.List(ctx, "usr_budi")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 1 || items[0].LastUsedAt == nil {
		t.Fatalf("items=%+v", items)
	}
	if *items[0].LastUsedAt != fixtureTime().Unix() {
		t.Fatalf("last used=%d", *items[0].LastUsedAt)
	}
}

func TestAssertionSignedByAnotherKeyIsRejected(t *testing.T) {
	ctx := context.Background()
	service := newTestService()
	relyingParty := ceremonyRelyingParty(t)
	device := newSoftwareAuthenticator(t)
	impostor := newSoftwareAuthenticator(t)
	impostor.credentialID = device.credentialID

	user, err := service.User(ctx, "usr_budi")
	if err != nil {
		t.Fatalf("user: %v", err)
	}
	_, session, err := relyingParty.BeginRegistration(user)
	if err != nil {
		t.Fatalf("begin registration: %v", err)
	}
	credential, err := relyingParty.FinishRegistration(
		user,
		*session,
		ceremonyRequest(t, device.registrationBody(t, session.Challenge)),
	)
	if err != nil {
		t.Fatalf("finish registration: %v", err)
	}
	if err := service.Save(ctx, "usr_budi", "Laptop", credential); err != nil {
		t.Fatalf("save: %v", err)
	}

	_, loginSession, err := relyingParty.BeginDiscoverableMediatedLogin(
		protocol.MediationDefault,
		webauthn.WithUserVerification(protocol.VerificationRequired),
	)
	if err != nil {
		t.Fatalf("begin login: %v", err)
	}
	if _, _, err := relyingParty.FinishPasskeyLogin(
		resolveUser(ctx, service),
		*loginSession,
		ceremonyRequest(t, impostor.assertionBody(t, loginSession.Challenge)),
	); err == nil {
		t.Fatal("assertion from a different key was accepted")
	}
}
