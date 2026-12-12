package passkeys

// RegisterRequest is the finished credential JSON plus the label the user
// chose; WebAuthn ignores the extra field.
type RegisterRequest struct {
	Name string `json:"name"`
}

type Summary struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	CreatedAt  int64  `json:"created_at"`
	LastUsedAt *int64 `json:"last_used_at"`
}

type LoginResponse struct {
	OK bool `json:"ok"`
}

type ListResponse struct {
	Items []Summary `json:"items"`
}
