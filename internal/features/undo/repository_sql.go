package undo

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sort"
	"time"

	undosqlc "bajet/internal/features/undo/sqlc"
	"bajet/internal/pkg/publicid"
)

type SQLRepository struct {
	db      *sql.DB
	queries *undosqlc.Queries
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db, queries: undosqlc.New(db)}
}

func (r *SQLRepository) Snapshot(ctx context.Context, budgetID int64) (Snapshot, error) {
	return snapshotBudget(ctx, r.db, budgetID)
}

func (r *SQLRepository) State(ctx context.Context, budgetID int64) (State, error) {
	return loadState(ctx, r.queries, budgetID)
}

func (r *SQLRepository) Record(ctx context.Context, input RecordInput) (bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	queries := r.queries.WithTx(tx)
	state, err := loadState(ctx, queries, input.BudgetID)
	if err != nil {
		return false, err
	}
	newID, err := insertNode(ctx, queries, state, input)
	if err != nil {
		return false, err
	}
	if err := pruneNodes(ctx, queries, input.BudgetID, newID); err != nil {
		return false, err
	}
	err = upsertHead(ctx, queries, input.BudgetID, sql.NullInt64{Int64: newID, Valid: true},
		sql.NullInt64{}, input.ActorUserID, input.CreatedAt)
	if err != nil {
		return false, err
	}
	return true, tx.Commit()
}

func insertNode(
	ctx context.Context,
	queries *undosqlc.Queries,
	state State,
	input RecordInput,
) (int64, error) {
	id, err := publicid.New()
	if err != nil {
		return 0, err
	}
	parent := nullID(state.Head.HeadNodeID)
	depth := depthFor(state.Nodes, state.Head.HeadNodeID)
	return queries.InsertUndoNode(ctx, undosqlc.InsertUndoNodeParams{
		PublicID:      id,
		BudgetID:      input.BudgetID,
		ParentID:      parent,
		ActorUserID:   sql.NullInt64{Int64: input.ActorUserID, Valid: true},
		Action:        input.Action,
		LabelKey:      input.LabelKey,
		LabelParams:   input.LabelParams,
		Target:        input.Target,
		InversePatch:  input.InversePatch,
		ForwardPatch:  input.ForwardPatch,
		SchemaVersion: schemaVersion,
		Depth:         depth,
		CreatedAt:     input.CreatedAt.UTC().Format(time.RFC3339),
	})
}

func depthFor(nodes []Node, parentID *int64) int64 {
	depth := int64(0)
	seen := make(map[int64]struct{})
	for parentID != nil {
		if _, ok := seen[*parentID]; ok {
			break
		}
		seen[*parentID] = struct{}{}
		node, ok := nodeByID(nodes, *parentID)
		if !ok {
			break
		}
		depth++
		parentID = node.ParentID
	}
	return depth
}

func pruneNodes(
	ctx context.Context,
	queries *undosqlc.Queries,
	budgetID int64,
	protectedID int64,
) error {
	rows, err := queries.ListUndoNodes(ctx, budgetID)
	if err != nil {
		return err
	}
	if len(rows) <= maxNodes {
		return nil
	}
	nodes := make(map[int64]Node, len(rows))
	for _, row := range rows {
		node := nodeFromRow(row)
		nodes[node.ID] = node
	}
	for len(nodes) > maxNodes {
		candidate, ok := oldestPrunable(nodes, protectedID)
		if !ok {
			return nil
		}
		if err := absorbNode(ctx, queries, nodes, candidate); err != nil {
			return err
		}
		if err := queries.DeleteUndoNode(ctx, candidate.ID); err != nil {
			return err
		}
		delete(nodes, candidate.ID)
	}
	return nil
}

func oldestPrunable(nodes map[int64]Node, protectedID int64) (Node, bool) {
	var selected Node
	found := false
	for _, node := range nodes {
		if node.ID == protectedID {
			continue
		}
		if !found || node.ID < selected.ID {
			selected = node
			found = true
		}
	}
	return selected, found
}

func absorbNode(
	ctx context.Context,
	queries *undosqlc.Queries,
	nodes map[int64]Node,
	candidate Node,
) error {
	for _, child := range childNodes(nodes, candidate.ID) {
		forward, err := composeEncodedPatches(candidate.ForwardPatch, child.ForwardPatch)
		if err != nil {
			return err
		}
		inverse, err := composeEncodedPatches(child.InversePatch, candidate.InversePatch)
		if err != nil {
			return err
		}
		depth := nodeDepthInMap(candidate.ParentID, nodes) + 1
		err = queries.MergeUndoNode(ctx, undosqlc.MergeUndoNodeParams{
			ParentID:     nullID(candidate.ParentID),
			InversePatch: inverse,
			ForwardPatch: forward,
			Depth:        depth,
			ID:           child.ID,
		})
		if err != nil {
			return err
		}
		child.ParentID = candidate.ParentID
		child.ForwardPatch = forward
		child.InversePatch = inverse
		child.Depth = depth
		nodes[child.ID] = child
	}
	return nil
}

func childNodes(nodes map[int64]Node, parentID int64) []Node {
	children := make([]Node, 0)
	for _, node := range nodes {
		if node.ParentID != nil && *node.ParentID == parentID {
			children = append(children, node)
		}
	}
	sort.Slice(children, func(i, j int) bool { return children[i].ID < children[j].ID })
	return children
}

func nodeDepthInMap(id *int64, nodes map[int64]Node) int64 {
	if id == nil {
		return -1
	}
	depth := int64(0)
	seen := make(map[int64]struct{})
	for id != nil {
		if _, ok := seen[*id]; ok {
			break
		}
		seen[*id] = struct{}{}
		node, ok := nodes[*id]
		if !ok {
			break
		}
		id = node.ParentID
		if id != nil {
			depth++
		}
	}
	return depth
}

func (r *SQLRepository) Undo(
	ctx context.Context,
	budgetID, actorID int64,
	at time.Time,
) (State, error) {
	return r.mutateHead(ctx, budgetID, actorID, at, func(
		tx *sql.Tx,
		queries *undosqlc.Queries,
		state State,
	) (sql.NullInt64, sql.NullInt64, error) {
		head, err := findNode(state.Nodes, state.Head.HeadNodeID)
		if err != nil {
			return sql.NullInt64{}, sql.NullInt64{}, ErrConflict
		}
		if err := applyEncoded(ctx, tx, head.InversePatch); err != nil {
			return sql.NullInt64{}, sql.NullInt64{}, err
		}
		parent := nullID(head.ParentID)
		redo := sql.NullInt64{Int64: head.ID, Valid: true}
		return parent, redo, nil
	})
}

func (r *SQLRepository) Redo(
	ctx context.Context,
	budgetID, actorID int64,
	at time.Time,
) (State, error) {
	return r.mutateHead(ctx, budgetID, actorID, at, func(
		tx *sql.Tx,
		_ *undosqlc.Queries,
		state State,
	) (sql.NullInt64, sql.NullInt64, error) {
		child, err := redoTarget(state)
		if err != nil {
			return sql.NullInt64{}, sql.NullInt64{}, err
		}
		if err := applyEncoded(ctx, tx, child.ForwardPatch); err != nil {
			return sql.NullInt64{}, sql.NullInt64{}, err
		}
		return sql.NullInt64{Int64: child.ID, Valid: true}, sql.NullInt64{}, nil
	})
}

func redoTarget(state State) (Node, error) {
	if state.Head.RedoChildID != nil {
		node, ok := nodeByID(state.Nodes, *state.Head.RedoChildID)
		if ok && sameParent(node.ParentID, state.Head.HeadNodeID) {
			return node, nil
		}
	}
	var selected Node
	found := false
	for _, node := range state.Nodes {
		if !sameParent(node.ParentID, state.Head.HeadNodeID) {
			continue
		}
		if !found || node.ID > selected.ID {
			selected = node
			found = true
		}
	}
	if !found {
		return Node{}, ErrConflict
	}
	return selected, nil
}

func (r *SQLRepository) Checkout(
	ctx context.Context,
	budgetID, actorID int64,
	targetPublicID *string,
	at time.Time,
) (State, error) {
	return r.mutateHead(ctx, budgetID, actorID, at, func(
		tx *sql.Tx,
		_ *undosqlc.Queries,
		state State,
	) (sql.NullInt64, sql.NullInt64, error) {
		return checkoutPlan(ctx, tx, state, targetPublicID)
	})
}

func checkoutPlan(
	ctx context.Context,
	tx *sql.Tx,
	state State,
	targetPublicID *string,
) (sql.NullInt64, sql.NullInt64, error) {
	targetID, err := resolveTarget(state.Nodes, targetPublicID)
	if err != nil {
		return sql.NullInt64{}, sql.NullInt64{}, err
	}
	if sameIDPtr(targetID, state.Head.HeadNodeID) {
		return nullID(targetID), nullID(state.Head.RedoChildID), nil
	}
	oldChain := ancestry(state.Nodes, state.Head.HeadNodeID)
	lca := lowestCommonAncestor(state.Nodes, oldChain, targetID)
	if err := revertTo(ctx, tx, state.Nodes, oldChain, lca); err != nil {
		return sql.NullInt64{}, sql.NullInt64{}, err
	}
	if err := replayTo(ctx, tx, state.Nodes, targetID, lca); err != nil {
		return sql.NullInt64{}, sql.NullInt64{}, err
	}
	redo := redoAfterCheckout(oldChain, lca, targetID)
	return nullID(targetID), nullID(redo), nil
}

func resolveTarget(nodes []Node, publicID *string) (*int64, error) {
	if publicID == nil || *publicID == "" {
		return nil, nil
	}
	for _, node := range nodes {
		if node.PublicID == *publicID {
			id := node.ID
			return &id, nil
		}
	}
	return nil, ErrNotFound
}

func ancestry(nodes []Node, id *int64) []int64 {
	var chain []int64
	for id != nil {
		chain = append(chain, *id)
		node, ok := nodeByID(nodes, *id)
		if !ok {
			break
		}
		id = node.ParentID
	}
	return chain
}

func lowestCommonAncestor(nodes []Node, oldChain []int64, targetID *int64) *int64 {
	targetSet := make(map[int64]struct{})
	for id := targetID; id != nil; {
		targetSet[*id] = struct{}{}
		node, ok := nodeByID(nodes, *id)
		if !ok {
			break
		}
		id = node.ParentID
	}
	for _, id := range oldChain {
		if _, ok := targetSet[id]; ok {
			return &id
		}
	}
	return nil
}

func revertTo(ctx context.Context, tx *sql.Tx, nodes []Node, chain []int64, lca *int64) error {
	for _, id := range chain {
		if lca != nil && id == *lca {
			break
		}
		node, _ := nodeByID(nodes, id)
		if err := applyEncoded(ctx, tx, node.InversePatch); err != nil {
			return err
		}
	}
	return nil
}

func replayTo(ctx context.Context, tx *sql.Tx, nodes []Node, targetID, lca *int64) error {
	if targetID == nil || sameIDPtr(targetID, lca) {
		return nil
	}
	chain := ancestry(nodes, targetID)
	start := len(chain) - 1
	if lca != nil {
		for index, id := range chain {
			if id == *lca {
				start = index - 1
				break
			}
		}
	}
	for i := start; i >= 0; i-- {
		node, _ := nodeByID(nodes, chain[i])
		if err := applyEncoded(ctx, tx, node.ForwardPatch); err != nil {
			return err
		}
	}
	return nil
}

func redoAfterCheckout(oldChain []int64, lca, targetID *int64) *int64 {
	if len(oldChain) == 0 {
		return nil
	}
	if targetID == nil {
		rootChild := oldChain[len(oldChain)-1]
		return &rootChild
	}
	if lca == nil || *lca != *targetID {
		return nil
	}
	for i, id := range oldChain {
		if id == *targetID && i > 0 {
			child := oldChain[i-1]
			return &child
		}
	}
	return nil
}

func (r *SQLRepository) mutateHead(
	ctx context.Context,
	budgetID, actorID int64,
	at time.Time,
	plan func(tx *sql.Tx, queries *undosqlc.Queries, state State) (sql.NullInt64, sql.NullInt64, error),
) (State, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return State{}, err
	}
	defer func() { _ = tx.Rollback() }()
	queries := r.queries.WithTx(tx)
	state, err := loadState(ctx, queries, budgetID)
	if err != nil {
		return State{}, err
	}
	headID, redoID, err := plan(tx, queries, state)
	if err != nil {
		return State{}, err
	}
	if err := upsertHead(ctx, queries, budgetID, headID, redoID, actorID, at); err != nil {
		return State{}, err
	}
	if err := tx.Commit(); err != nil {
		return State{}, err
	}
	return r.State(ctx, budgetID)
}

func applyEncoded(ctx context.Context, tx *sql.Tx, raw string) error {
	patch, err := decodePatch(raw)
	if err != nil {
		return err
	}
	return applyPatch(ctx, tx, patch)
}

func loadState(ctx context.Context, queries *undosqlc.Queries, budgetID int64) (State, error) {
	rows, err := queries.ListUndoNodes(ctx, budgetID)
	if err != nil {
		return State{}, err
	}
	nodes := make([]Node, 0, len(rows))
	for _, row := range rows {
		nodes = append(nodes, nodeFromRow(row))
	}
	head := Head{BudgetID: budgetID}
	stored, err := queries.GetUndoHead(ctx, budgetID)
	if err == nil {
		head = Head{
			BudgetID:    stored.BudgetID,
			HeadNodeID:  idPtr(stored.HeadNodeID),
			RedoChildID: idPtr(stored.RedoChildID),
			UpdatedAt:   stored.UpdatedAt,
			UpdatedBy:   idPtr(stored.UpdatedBy),
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return State{}, err
	}
	return State{Head: head, Nodes: nodes}, nil
}

func nodeFromRow(row undosqlc.UndoNode) Node {
	return Node{
		ID:            row.ID,
		PublicID:      row.PublicID,
		BudgetID:      row.BudgetID,
		ParentID:      idPtr(row.ParentID),
		ActorUserID:   idPtr(row.ActorUserID),
		Action:        row.Action,
		LabelKey:      row.LabelKey,
		LabelParams:   row.LabelParams,
		Target:        row.Target,
		InversePatch:  row.InversePatch,
		ForwardPatch:  row.ForwardPatch,
		SchemaVersion: row.SchemaVersion,
		Depth:         row.Depth,
		CreatedAt:     parseTime(row.CreatedAt),
	}
}

func upsertHead(
	ctx context.Context,
	queries *undosqlc.Queries,
	budgetID int64,
	headID, redoID sql.NullInt64,
	actorID int64,
	at time.Time,
) error {
	return queries.UpsertUndoHead(ctx, undosqlc.UpsertUndoHeadParams{
		BudgetID:    budgetID,
		HeadNodeID:  headID,
		RedoChildID: redoID,
		UpdatedAt:   at.UTC().Format(time.RFC3339),
		UpdatedBy:   sql.NullInt64{Int64: actorID, Valid: true},
	})
}

func nodeByID(nodes []Node, id int64) (Node, bool) {
	for _, node := range nodes {
		if node.ID == id {
			return node, true
		}
	}
	return Node{}, false
}

func findNode(nodes []Node, id *int64) (Node, error) {
	if id == nil {
		return Node{}, ErrConflict
	}
	node, ok := nodeByID(nodes, *id)
	if !ok {
		return Node{}, ErrConflict
	}
	return node, nil
}

func nullID(id *int64) sql.NullInt64 {
	if id == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *id, Valid: true}
}

func idPtr(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	id := value.Int64
	return &id
}

func sameParent(parent, head *int64) bool {
	return sameIDPtr(parent, head)
}

func sameIDPtr(left, right *int64) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func parseTime(raw string) time.Time {
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}
	}
	return parsed
}

func parseLabelParams(raw string) map[string]any {
	params := map[string]any{}
	if err := json.Unmarshal([]byte(raw), &params); err != nil {
		return map[string]any{}
	}
	return params
}
