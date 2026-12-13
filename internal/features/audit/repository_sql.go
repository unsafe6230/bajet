package audit

import (
	"context"
	"database/sql"
	"time"

	auditsqlc "bajet/internal/features/audit/sqlc"
)

type SQLRepository struct {
	queries *auditsqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{queries: auditsqlc.New(db)}
}

func (r *SQLRepository) Insert(ctx context.Context, event Event, detail string) error {
	return r.queries.InsertAuditEvent(ctx, auditsqlc.InsertAuditEventParams{
		PublicID:      event.PublicID,
		BudgetID:      nullID(event.BudgetID),
		ActorUserID:   nullID(event.ActorUserID),
		DeviceTokenID: nullID(event.DeviceTokenID),
		Action:        event.Action,
		Target:        event.Target,
		Ip:            event.IP,
		UserAgent:     event.UserAgent,
		Detail:        detail,
		CreatedAt:     event.CreatedAt.UTC().Format(time.RFC3339),
	})
}

func (r *SQLRepository) List(
	ctx context.Context,
	budgetID int64,
	action string,
	limit, offset int,
) ([]Event, error) {
	rows, err := r.queries.ListAuditEvents(ctx, auditsqlc.ListAuditEventsParams{
		BudgetID: sql.NullInt64{Int64: budgetID, Valid: true},
		Action:   actionParam(action),
		Limit:    int64(limit),
		Offset:   int64(offset),
	})
	if err != nil {
		return nil, err
	}
	events := make([]Event, 0, len(rows))
	for _, row := range rows {
		events = append(events, Event{
			PublicID:   row.PublicID,
			Action:     row.Action,
			Target:     row.Target,
			IP:         row.Ip,
			UserAgent:  row.UserAgent,
			DetailText: row.Detail,
			Actor:      row.ActorName,
			Device:     row.DeviceName,
			CreatedAt:  parseTime(row.CreatedAt),
		})
	}
	return events, nil
}

func (r *SQLRepository) Count(ctx context.Context, budgetID int64, action string) (int64, error) {
	return r.queries.CountAuditEvents(ctx, auditsqlc.CountAuditEventsParams{
		BudgetID: sql.NullInt64{Int64: budgetID, Valid: true},
		Action:   actionParam(action),
	})
}

func (r *SQLRepository) DefaultBudget(ctx context.Context, userID int64) (int64, error) {
	return r.queries.DefaultBudgetID(ctx, userID)
}

func nullID(value *int64) sql.NullInt64 {
	if value == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *value, Valid: true}
}

func actionParam(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func parseTime(raw string) time.Time {
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}
	}
	return parsed
}
