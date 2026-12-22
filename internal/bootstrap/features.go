package bootstrap

import (
	"context"
	"net/url"

	"bajet/internal/features/accounts"
	"bajet/internal/features/apitoken"
	"bajet/internal/features/audit"
	"bajet/internal/features/auth"
	"bajet/internal/features/backup"
	"bajet/internal/features/budget"
	"bajet/internal/features/categories"
	"bajet/internal/features/export"
	"bajet/internal/features/imports"
	"bajet/internal/features/passkeys"
	"bajet/internal/features/payees"
	"bajet/internal/features/reminders"
	"bajet/internal/features/schedules"
	"bajet/internal/features/setup"
	"bajet/internal/features/sitesettings"
	"bajet/internal/features/transactions"
	"bajet/internal/features/undo"
	"bajet/internal/features/users"

	"github.com/go-webauthn/webauthn/webauthn"
)

func (a *application) buildFeatures(dependencies Dependencies) {
	userService := users.NewService(users.NewSQLRepository(a.db), a.now)
	authService := auth.NewService(
		auth.NewSQLRepository(a.db),
		auth.NewLockout(a.now, auth.MaxFailures, auth.Window),
		a.now,
	)
	passkeyService := passkeys.NewService(passkeys.NewSQLRepository(a.db), a.now)
	budgetService := budget.NewService(budget.NewSQLRepository(a.db), a.now)
	auditService := audit.NewService(audit.NewSQLRepository(a.db), a.log, a.now).
		WithBudgets(budgetLookup{budgets: budgetService})
	siteSettingsService := sitesettings.NewService(
		sitesettings.NewSQLRepository(a.db),
		a.now,
		dependencies.Config.App.BaseURL,
	)
	authService.WithAudit(auditService)
	authService.WithOAuth(
		authSettings{settings: siteSettingsService},
		dependencies.Config.App.BaseURL,
	)
	budgetService.WithAudit(auditService)
	setupService := setup.NewService(setup.NewSQLRepository(a.db), a.now)
	accountService := accounts.NewService(accounts.NewSQLRepository(a.db), a.now)
	categoryService := categories.NewService(categories.NewSQLRepository(a.db), a.now)
	payeeService := payees.NewService(payees.NewSQLRepository(a.db), a.now)
	transactionService := transactions.NewService(transactions.NewSQLRepository(a.db), a.now)
	undoService := undo.NewService(undo.NewSQLRepository(a.db), a.now)
	scheduleService := schedules.NewService(schedules.NewSQLRepository(a.db), a.now)
	reminderService := reminders.NewService(reminders.NewSQLRepository(a.db), a.now)
	importService := imports.NewService(
		imports.NewSQLRepository(a.db),
		a.db,
		transactionService,
		imports.Options{
			DataDir:  dependencies.Config.App.DataDir,
			MaxBytes: dependencies.Config.Import.MaxBytes,
			Workers:  dependencies.Config.Import.Workers,
		},
		a.log,
		a.now,
	).WithAudit(auditService)
	if a.devices != nil {
		a.devices.WithAudit(auditService).WithBudgets(deviceBudgetLookup{budgets: budgetService})
	}
	backupService := a.backupSvc
	if backupService == nil {
		backupService = backup.NewService(backup.Options{
			DB:         a.db,
			DBPath:     dependencies.Config.DB.FilePath(dependencies.Config.App.DataDir),
			DataDir:    dependencies.Config.App.DataDir,
			BackupsDir: dependencies.Config.App.DataDir + "/backups",
			Version:    Version(),
			Now:        a.now,
			Recorder:   auditService,
		})
	}
	a.backupSvc = backupService
	exportService := export.NewService(a.db, Version(), a.now)

	signer := sessionSigner{users: userService, budgets: budgetService}
	webAuthn := newWebAuthn(dependencies)

	a.users = users.NewHandler(userService, a.log)
	a.siteSettings = sitesettings.NewHandler(siteSettingsService, a.log)
	a.auth = auth.NewHandler(authService, signer, a.log)
	a.auth.WithOAuth(oauthStore{}, dependencies.Config.App.BaseURL)
	if a.devices != nil {
		a.auth.WithDevices(deviceIssuer{devices: a.devices})
	}
	a.passkeys = passkeys.NewHandler(
		passkeyService,
		webAuthn,
		signer,
		ceremonyStore{},
		a.log,
		a.now,
	)
	a.budget = budget.NewHandler(budgetService, a.log)
	a.setup = setup.NewHandler(setupService, signer, a.log)
	a.ledger = accounts.NewHandler(accountService, a.log)
	a.categories = categories.NewHandler(categoryService, a.log)
	a.payees = payees.NewHandler(payeeService, a.log)
	a.transactions = transactions.NewHandler(transactionService, a.log)
	a.undoSvc = undoService
	a.undo = undo.NewHandler(undoService, a.log)
	a.schedules = schedules.NewHandler(scheduleService, a.log)
	a.reminders = reminders.NewHandler(reminderService, a.log)
	a.imports = imports.NewHandler(importService, a.log)
	a.importRunner = importService
	if dependencies.Devices != nil {
		a.deviceTokens = apitoken.NewHandler(dependencies.Devices, a.log)
	}
	a.audit = audit.NewHandler(auditService, a.log)
	a.backup = backup.NewHandler(backupService, a.log)
	a.exports = export.NewHandler(exportService, a.now, a.log)
	a.scopes = budgetService
	a.accounts = userService
}

// budgetLookup adapts the budget slice to the audit slice's narrow contract.
type budgetLookup struct {
	budgets *budget.Service
}

func (b budgetLookup) DefaultScopeID(ctx context.Context, userID int64) (int64, error) {
	membership, err := b.budgets.DefaultScope(ctx, userID)
	if err != nil {
		return 0, err
	}
	return membership.ID, nil
}

// deviceBudgetLookup adapts the budget slice to device pairing.
type deviceBudgetLookup struct {
	budgets *budget.Service
}

func (b deviceBudgetLookup) ResolveBudget(
	ctx context.Context,
	userID int64,
) (apitoken.BudgetRef, error) {
	membership, err := b.budgets.DefaultScope(ctx, userID)
	if err != nil {
		return apitoken.BudgetRef{}, err
	}
	detail, err := b.budgets.Get(ctx, membership.PublicID)
	if err != nil {
		return apitoken.BudgetRef{}, err
	}
	return apitoken.BudgetRef{
		ID: membership.ID, PublicID: membership.PublicID, Name: detail.Name,
	}, nil
}

func newWebAuthn(dependencies Dependencies) *webauthn.WebAuthn {
	parsed := mustParseBaseURL(dependencies.Config.App.BaseURL)
	origin := parsed.Scheme + "://" + parsed.Host
	displayName := dependencies.Config.App.Name
	if displayName == "" {
		displayName = "Bajet"
	}
	created, err := webauthn.New(&webauthn.Config{
		RPDisplayName: displayName,
		RPID:          parsed.Hostname(),
		RPOrigins:     []string{origin},
	})
	if err != nil {
		panic(err)
	}
	return created
}

func mustParseBaseURL(raw string) *url.URL {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Hostname() == "" {
		panic("APP_BASE_URL must be an absolute URL for passkeys")
	}
	return parsed
}

// deviceIssuer adapts the device token slice to the auth handler's contract.
type deviceIssuer struct {
	devices *apitoken.Service
}

func (d deviceIssuer) IssuePasswordLogin(
	ctx context.Context,
	userID int64,
	platform string,
) (string, error) {
	created, err := d.devices.Create(ctx, userID, apitoken.CreateRequest{
		Name:     "Login " + platform,
		Platform: platform,
	})
	if err != nil {
		return "", err
	}
	return created.Token, nil
}

// authSettings adapts the site settings slice to the auth slice's narrow view.
type authSettings struct {
	settings *sitesettings.Service
}

func (a authSettings) PublicRegistration(ctx context.Context) (bool, error) {
	return a.settings.PublicRegistration(ctx)
}

func (a authSettings) Provider(
	ctx context.Context,
	name string,
) (auth.OAuthProviderConfig, error) {
	provider, err := a.settings.Provider(ctx, name)
	if err != nil {
		return auth.OAuthProviderConfig{}, err
	}
	return auth.OAuthProviderConfig{
		Provider:        provider.Provider,
		Enabled:         provider.Enabled,
		ClientID:        provider.ClientID,
		ClientSecret:    provider.ClientSecret,
		IssuerURL:       provider.IssuerURL,
		Scopes:          provider.Scopes,
		AppleTeamID:     provider.AppleTeamID,
		AppleKeyID:      provider.AppleKeyID,
		ApplePrivateKey: provider.ApplePrivateKey,
	}, nil
}
