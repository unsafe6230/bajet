// Package audit records who did what, from which address, without ever storing
// a secret. Recording is best effort: a failed audit write must never fail the
// business transaction it describes.
package audit

const (
	ActionLogin           = "auth.login"
	ActionLoginFailed     = "auth.login_failed"
	ActionRegister        = "auth.register"
	ActionPaired          = "device.paired"
	ActionRotated         = "device.rotated"
	ActionRevoked         = "device.revoked"
	ActionImportCommitted = "import.committed"
	ActionImportFailed    = "import.failed"
	ActionMemberAdded     = "budget.member_added"
	ActionMemberRemoved   = "budget.member_removed"
	ActionBackupCreated   = "backup.created"
)
