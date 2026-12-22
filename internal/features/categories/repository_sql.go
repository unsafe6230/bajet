package categories

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	categoriessqlc "bajet/internal/features/categories/sqlc"
	"bajet/internal/pkg/sqltime"
)

type SQLRepository struct {
	db      *sql.DB
	queries *categoriessqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db, queries: categoriessqlc.New(db)}
}

func (r *SQLRepository) ListGroups(ctx context.Context, budgetID int64) ([]Group, error) {
	rows, err := r.queries.ListCategoryGroups(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	result := make([]Group, 0, len(rows))
	for _, row := range rows {
		result = append(result, Group{
			ID: row.ID, PublicID: row.PublicID, BudgetID: row.BudgetID,
			Name: row.Name, SortOrder: int(row.SortOrder), IsHidden: row.IsHidden == 1,
			IsLocked: row.IsLocked,
		})
	}
	return result, nil
}

func (r *SQLRepository) GetGroup(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (Group, error) {
	row, err := r.queries.GetCategoryGroup(ctx, categoriessqlc.GetCategoryGroupParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Group{}, ErrNotFound
	}
	if err != nil {
		return Group{}, err
	}
	return Group{
		ID: row.ID, PublicID: row.PublicID, BudgetID: row.BudgetID,
		Name: row.Name, SortOrder: int(row.SortOrder), IsHidden: row.IsHidden == 1,
		IsLocked: row.IsLocked,
	}, nil
}

func (r *SQLRepository) CreateGroup(
	ctx context.Context,
	group Group,
	at time.Time,
) (Group, error) {
	row, err := r.queries.CreateCategoryGroup(ctx, categoriessqlc.CreateCategoryGroupParams{
		PublicID: group.PublicID, BudgetID: group.BudgetID, Name: group.Name,
		SortOrder: int64(group.SortOrder), IsHidden: boolInt(group.IsHidden),
		CreatedAt: sqltime.Format(at), UpdatedAt: sqltime.Format(at),
	})
	if err != nil {
		return Group{}, err
	}
	group.ID = row.ID
	return group, nil
}

func (r *SQLRepository) UpdateGroup(ctx context.Context, group Group, at time.Time) error {
	affected, err := r.queries.UpdateCategoryGroup(
		ctx,
		categoriessqlc.UpdateCategoryGroupParams{
			Name: group.Name, SortOrder: int64(group.SortOrder),
			IsHidden: boolInt(group.IsHidden), UpdatedAt: sqltime.Format(at),
			BudgetID: group.BudgetID, PublicID: group.PublicID,
		},
	)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) ReorderGroups(
	ctx context.Context,
	budgetID int64,
	groups []Group,
	at time.Time,
) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	queries := r.queries.WithTx(tx)
	for _, group := range groups {
		affected, err := queries.UpdateCategoryGroup(
			ctx,
			categoriessqlc.UpdateCategoryGroupParams{
				Name: group.Name, SortOrder: int64(group.SortOrder),
				IsHidden: boolInt(group.IsHidden), UpdatedAt: sqltime.Format(at),
				BudgetID: budgetID, PublicID: group.PublicID,
			},
		)
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrNotFound
		}
	}
	return tx.Commit()
}

func (r *SQLRepository) DeleteGroup(ctx context.Context, budgetID int64, publicID string) error {
	affected, err := r.queries.DeleteCategoryGroup(ctx, categoriessqlc.DeleteCategoryGroupParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if err != nil {
		if strings.Contains(err.Error(), "FOREIGN KEY") {
			return ErrGroupInUse
		}
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) List(ctx context.Context, budgetID int64) ([]Category, error) {
	rows, err := r.queries.ListCategories(ctx, budgetID)
	if err != nil {
		return nil, err
	}
	result := make([]Category, 0, len(rows))
	for _, row := range rows {
		result = append(result, categoryFromRow(row))
	}
	return result, nil
}

func (r *SQLRepository) Get(
	ctx context.Context,
	budgetID int64,
	publicID string,
) (Category, error) {
	row, err := r.queries.GetCategory(ctx, categoriessqlc.GetCategoryParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Category{}, ErrNotFound
	}
	if err != nil {
		return Category{}, err
	}
	return Category{
		ID: row.ID, PublicID: row.PublicID, BudgetID: row.BudgetID, GroupID: row.GroupID,
		GroupPublicID: row.GroupPublicID, GroupName: row.GroupName, Name: row.Name,
		SortOrder: int(row.SortOrder), IsHidden: row.IsHidden == 1, IsDeleted: row.IsDeleted == 1,
	}, nil
}

func (r *SQLRepository) Create(
	ctx context.Context,
	category Category,
	at time.Time,
) (Category, error) {
	row, err := r.queries.CreateCategory(ctx, categoriessqlc.CreateCategoryParams{
		PublicID: category.PublicID, BudgetID: category.BudgetID,
		GroupPublicID: category.GroupPublicID, Name: category.Name,
		SortOrder: int64(category.SortOrder), IsHidden: boolInt(category.IsHidden),
		CreatedAt: sqltime.Format(at), UpdatedAt: sqltime.Format(at),
	})
	if err != nil {
		return Category{}, err
	}
	category.ID = row.ID
	category.GroupID = row.GroupID
	return category, nil
}

func (r *SQLRepository) Update(ctx context.Context, category Category, at time.Time) error {
	affected, err := r.queries.UpdateCategory(ctx, categoriessqlc.UpdateCategoryParams{
		GroupPublicID: category.GroupPublicID, Name: category.Name,
		SortOrder: int64(category.SortOrder), IsHidden: boolInt(category.IsHidden),
		UpdatedAt: sqltime.Format(at), BudgetID: category.BudgetID,
		PublicID: category.PublicID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SQLRepository) ReorderCategories(
	ctx context.Context,
	budgetID int64,
	categories []Category,
	at time.Time,
) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	queries := r.queries.WithTx(tx)
	for _, category := range categories {
		affected, err := queries.UpdateCategory(
			ctx,
			categoriessqlc.UpdateCategoryParams{
				GroupPublicID: category.GroupPublicID, Name: category.Name,
				SortOrder: int64(category.SortOrder), IsHidden: boolInt(category.IsHidden),
				UpdatedAt: sqltime.Format(at), BudgetID: budgetID,
				PublicID: category.PublicID,
			},
		)
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrNotFound
		}
	}
	return tx.Commit()
}

func (r *SQLRepository) Delete(
	ctx context.Context,
	budgetID int64,
	publicID string,
	at time.Time,
) error {
	category, err := r.Get(ctx, budgetID, publicID)
	if err != nil {
		return err
	}
	usage, err := r.queries.CategoryUsage(ctx, sql.NullInt64{Int64: category.ID, Valid: true})
	if err != nil {
		return err
	}
	if usage > 0 {
		if _, err := r.queries.SoftDeleteCategory(ctx, categoriessqlc.SoftDeleteCategoryParams{
			UpdatedAt: sqltime.Format(at), BudgetID: budgetID, PublicID: publicID,
		}); err != nil {
			return err
		}
		return ErrCategoryInUse
	}
	affected, err := r.queries.HardDeleteCategory(ctx, categoriessqlc.HardDeleteCategoryParams{
		BudgetID: budgetID, PublicID: publicID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func categoryFromRow(row categoriessqlc.ListCategoriesRow) Category {
	return Category{
		ID: row.ID, PublicID: row.PublicID, BudgetID: row.BudgetID, GroupID: row.GroupID,
		GroupPublicID: row.GroupPublicID, GroupName: row.GroupName, Name: row.Name,
		SortOrder: int(row.SortOrder), IsHidden: row.IsHidden == 1, IsDeleted: row.IsDeleted == 1,
	}
}

func boolInt(value bool) int64 {
	if value {
		return 1
	}
	return 0
}
