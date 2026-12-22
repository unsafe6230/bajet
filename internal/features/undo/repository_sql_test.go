package undo

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"bajet/internal/platform/database"
)

func openUndoTestDB(t *testing.T) (*database.DB, *Service, *SQLRepository) {
	t.Helper()
	db, err := database.OpenFile(filepath.Join(t.TempDir(), "undo.db"), true)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	seed := []string{
		`INSERT INTO users (public_id, username, display_name, password_hash, created_at, updated_at)
		 VALUES ('u1', 'owner', 'Owner', 'x', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO budgets (public_id, name, currency, timezone, first_month, created_by, created_at, updated_at)
		 VALUES ('b1', 'Rumah', 'IDR', 'Asia/Jakarta', '2026-01', 1, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO budget_members (budget_id, user_id, role, created_at)
		 VALUES (1, 1, 'owner', '2026-01-01T00:00:00Z')`,
		`INSERT INTO category_groups (public_id, budget_id, name, sort_order, created_at, updated_at)
		 VALUES ('g1', 1, 'Rumah', 0, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO categories (public_id, budget_id, group_id, name, sort_order, created_at, updated_at)
		 VALUES ('c1', 1, 1, 'Sewa', 0, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO accounts (public_id, budget_id, name, kind, opening_balance_minor, is_on_budget, sort_order, created_at, updated_at)
		 VALUES ('a1', 1, 'Tunai', 'checking', 0, 1, 0, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		`INSERT INTO payees (public_id, budget_id, name, created_at, updated_at)
		 VALUES ('p1', 1, 'Toko', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
	}
	for _, statement := range seed {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	now := base
	repo := NewSQLRepository(db.DB)
	service := NewService(repo, func() time.Time {
		now = now.Add(time.Second)
		return now
	})
	return db, service, repo
}

type modelNode struct {
	id     string
	parent string
	order  int
	state  Snapshot
}

type undoModel struct {
	nodes map[string]*modelNode
	order []string
	head  string
	redo  string
	root  Snapshot
}

func newUndoModel(root Snapshot) *undoModel {
	return &undoModel{nodes: map[string]*modelNode{}, root: root}
}

func (m *undoModel) stateFor(id string) Snapshot {
	if id == "" {
		return m.root
	}
	return m.nodes[id].state
}

func (m *undoModel) childrenOf(parent string) []string {
	result := make([]string, 0)
	for _, id := range m.order {
		if m.nodes[id].parent == parent {
			result = append(result, id)
		}
	}
	return result
}

func (m *undoModel) expectedRedo() string {
	if m.redo != "" {
		node := m.nodes[m.redo]
		if node != nil && node.parent == m.head {
			return m.redo
		}
	}
	children := m.childrenOf(m.head)
	if len(children) == 0 {
		return ""
	}
	return children[len(children)-1]
}

func (m *undoModel) expectedCheckoutRedo(oldHead, target string) string {
	if target == oldHead {
		return m.redo
	}
	if oldHead == "" {
		return ""
	}
	chain := make([]string, 0)
	for current := oldHead; current != ""; current = m.nodes[current].parent {
		chain = append(chain, current)
	}
	if target == "" {
		return chain[len(chain)-1]
	}
	for index, id := range chain {
		if id != target {
			continue
		}
		if index == 0 {
			return ""
		}
		return chain[index-1]
	}
	return ""
}

func snapshotActual(t *testing.T, ctx context.Context, db *database.DB) Snapshot {
	t.Helper()
	snap, err := snapshotBudget(ctx, db.DB, 1)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	return snap
}

func assertSnapshotsEqual(t *testing.T, label string, got, want Snapshot) {
	t.Helper()
	if reflect.DeepEqual(got, want) {
		return
	}
	gotJSON, _ := json.Marshal(got)
	wantJSON, _ := json.Marshal(want)
	t.Fatalf("%s: snapshot mismatch\n got=%s\nwant=%s", label, gotJSON, wantJSON)
}

func treeHead(tree TreeResponse) string {
	if tree.HeadID == nil {
		return ""
	}
	return *tree.HeadID
}

func treeRedo(tree TreeResponse) string {
	if tree.RedoID == nil {
		return ""
	}
	return *tree.RedoID
}

func nodeIDPtr(id string) *string {
	if id == "" {
		return nil
	}
	return &id
}

func verifyTreeShape(
	t *testing.T,
	tree TreeResponse,
	expected map[string]string,
	expectedHead string,
) {
	t.Helper()
	if treeHead(tree) != expectedHead {
		t.Fatalf("head=%q want=%q", treeHead(tree), expectedHead)
	}
	byID := make(map[string]NodeResponse, len(tree.Nodes))
	for _, node := range tree.Nodes {
		if _, exists := byID[node.ID]; exists {
			t.Fatalf("duplicate node %q", node.ID)
		}
		byID[node.ID] = node
	}
	expectedPath := map[string]bool{}
	for current := expectedHead; current != ""; {
		expectedPath[current] = true
		parent := expected[current]
		if parent == current {
			t.Fatalf("cycle at %q", current)
		}
		current = parent
	}
	activeCount := 0
	for _, node := range tree.Nodes {
		parent := ""
		if node.ParentID != nil {
			parent = *node.ParentID
			if _, ok := byID[parent]; !ok {
				t.Fatalf("node %q has missing parent %q", node.ID, parent)
			}
		}
		if parent != expected[node.ID] {
			t.Fatalf("node %q parent=%q want=%q", node.ID, parent, expected[node.ID])
		}
		if node.Active {
			activeCount++
			if node.ID != expectedHead {
				t.Fatalf("node %q active but head=%q", node.ID, expectedHead)
			}
		}
		if node.OnHeadPath != expectedPath[node.ID] {
			t.Fatalf(
				"node %q on_head_path=%v want=%v",
				node.ID,
				node.OnHeadPath,
				expectedPath[node.ID],
			)
		}
		if node.Depth != expectedDepth(expected, node.ID) {
			t.Fatalf(
				"node %q depth=%d want=%d",
				node.ID,
				node.Depth,
				expectedDepth(expected, node.ID),
			)
		}
	}
	wantActive := 0
	if expectedHead != "" {
		wantActive = 1
	}
	if activeCount != wantActive {
		t.Fatalf("active count=%d want=%d", activeCount, wantActive)
	}
}

func expectedDepth(parents map[string]string, id string) int {
	depth := 0
	seen := map[string]bool{}
	for current := id; current != ""; {
		if seen[current] {
			break
		}
		seen[current] = true
		parent := parents[current]
		if parent == "" {
			break
		}
		depth++
		current = parent
	}
	return depth
}

func randomMutation(ctx context.Context, db *database.DB, rng *rand.Rand, step int) error {
	now := time.Date(2026, 1, 1, 0, 0, step%60, 0, time.UTC).Format(time.RFC3339)
	unique := fmt.Sprintf("%d_%d", step, rng.Intn(1_000_000))
	switch rng.Intn(11) {
	case 0:
		_, err := db.ExecContext(
			ctx,
			`INSERT INTO payees (public_id, budget_id, name, created_at, updated_at) VALUES (?, 1, ?, ?, ?)`,
			"tp_"+unique,
			"Pihak "+unique,
			now,
			now,
		)
		return err
	case 1:
		_, err := db.ExecContext(ctx,
			`UPDATE payees SET name = ?, updated_at = ? WHERE id = 1`,
			"Toko "+unique, now)
		return err
	case 2:
		return insertRandomTransaction(ctx, db, unique, step, now)
	case 3:
		var id int64
		err := db.QueryRowContext(ctx, `SELECT id FROM transactions WHERE budget_id = 1 ORDER BY id LIMIT 1`).
			Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return insertRandomTransaction(ctx, db, unique, step, now)
		}
		if err != nil {
			return err
		}
		_, err = db.ExecContext(ctx,
			`UPDATE transactions SET amount_minor = ?, memo = ?, updated_at = ? WHERE id = ?`,
			int64(2000+step*17+rng.Intn(900)), "Ubah "+unique, now, id)
		return err
	case 4:
		var id int64
		err := db.QueryRowContext(
			ctx,
			`SELECT id FROM transactions WHERE budget_id = 1 AND deleted_at IS NULL ORDER BY id LIMIT 1`,
		).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return insertRandomTransaction(ctx, db, unique, step, now)
		}
		if err != nil {
			return err
		}
		_, err = db.ExecContext(ctx,
			`UPDATE transactions SET deleted_at = ?, updated_at = ? WHERE id = ?`, now, now, id)
		return err
	case 5:
		month := "2026-01"
		if rng.Intn(2) == 0 {
			month = "2026-02"
		}
		amount := int64(step*1000 + rng.Intn(900) + 1)
		_, err := db.ExecContext(
			ctx,
			`INSERT INTO budget_assignments (budget_id, month, category_id, amount_minor, updated_at)
			 VALUES (1, ?, 1, ?, ?)
			 ON CONFLICT (budget_id, month, category_id)
			 DO UPDATE SET amount_minor = excluded.amount_minor, updated_at = excluded.updated_at`,
			month,
			amount,
			now,
		)
		return err
	case 6:
		var count int
		if err := db.QueryRowContext(
			ctx,
			`SELECT count(*) FROM target_snoozes WHERE category_id = 1 AND month = '2026-03'`,
		).Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			_, err := db.ExecContext(
				ctx,
				`DELETE FROM target_snoozes WHERE category_id = 1 AND month = '2026-03'`,
			)
			return err
		}
		_, err := db.ExecContext(
			ctx,
			`INSERT INTO target_snoozes (category_id, month, created_at) VALUES (1, '2026-03', ?)`,
			now,
		)
		return err
	case 7:
		var txID int64
		err := db.QueryRowContext(ctx, `SELECT id FROM transactions WHERE budget_id = 1 ORDER BY id LIMIT 1`).
			Scan(&txID)
		if errors.Is(err, sql.ErrNoRows) {
			return insertRandomTransaction(ctx, db, unique, step, now)
		}
		if err != nil {
			return err
		}
		_, err = db.ExecContext(
			ctx,
			`INSERT INTO transaction_splits (budget_id, transaction_id, category_id, amount_minor, memo, created_at)
			 VALUES (1, ?, 1, ?, ?, ?)`,
			txID,
			int64(100+rng.Intn(900)),
			"Split "+unique,
			now,
		)
		return err
	case 8:
		_, err := db.ExecContext(ctx,
			`UPDATE accounts SET opening_balance_minor = ?, updated_at = ? WHERE id = 1`,
			int64(step*100+rng.Intn(99)+1), now)
		return err
	case 9:
		_, err := db.ExecContext(
			ctx,
			`INSERT INTO schedules (public_id, budget_id, account_id, category_id, name, amount_minor, memo,
			                        frequency, due_on, is_active, created_at, updated_at)
			 VALUES (?, 1, 1, 1, ?, ?, '', 'monthly', '2026-01-20', 1, ?, ?)`,
			"ts_"+unique,
			"Jadwal "+unique,
			int64(5000+rng.Intn(1000)),
			now,
			now,
		)
		return err
	default:
		var id int64
		err := db.QueryRowContext(
			ctx,
			`SELECT id FROM payees WHERE budget_id = 1 AND id > 1 ORDER BY id DESC LIMIT 1`,
		).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			_, insertErr := db.ExecContext(
				ctx,
				`INSERT INTO payees (public_id, budget_id, name, created_at, updated_at) VALUES (?, 1, ?, ?, ?)`,
				"tp_"+unique,
				"Pihak "+unique,
				now,
				now,
			)
			return insertErr
		}
		if err != nil {
			return err
		}
		_, err = db.ExecContext(ctx, `DELETE FROM payees WHERE id = ?`, id)
		return err
	}
}

func insertRandomTransaction(
	ctx context.Context,
	db *database.DB,
	unique string,
	step int,
	now string,
) error {
	_, err := db.ExecContext(
		ctx,
		`INSERT INTO transactions (public_id, budget_id, account_id, category_id, occurred_on, amount_minor,
		                           memo, state, source, created_by, created_at, updated_at)
		 VALUES (?, 1, 1, 1, '2026-01-15', ?, ?, 'uncleared', 'manual', 1, ?, ?)`,
		"tt_"+unique,
		int64(1000+step*13),
		"Memo "+unique,
		now,
		now,
	)
	return err
}

func TestUndoTreeRandomizedCheckoutConsistency(t *testing.T) {
	for _, seed := range []int64{1, 2, 3} {
		seed := seed
		t.Run(fmt.Sprintf("seed-%d", seed), func(t *testing.T) {
			ctx := context.Background()
			db, service, _ := openUndoTestDB(t)
			rng := rand.New(rand.NewSource(seed))
			root := snapshotActual(t, ctx, db)
			model := newUndoModel(root)
			parents := map[string]string{}
			for step := 0; step < 90; step++ {
				runRandomStep(t, ctx, db, service, rng, model, parents, step)
			}
		})
	}
}

func runRandomStep(
	t *testing.T,
	ctx context.Context,
	db *database.DB,
	service *Service,
	rng *rand.Rand,
	model *undoModel,
	parents map[string]string,
	step int,
) {
	t.Helper()
	roll := rng.Intn(100)
	switch {
	case roll < 55 || (model.head == "" && roll < 70):
		mutateAndRecord(t, ctx, db, service, rng, model, parents, step)
	case roll < 70:
		undoStep(t, ctx, db, service, model, parents, step)
	case roll < 80:
		redoStep(t, ctx, db, service, model, parents, step)
	default:
		checkoutRandom(t, ctx, db, service, rng, model, parents, step)
	}
	actual := snapshotActual(t, ctx, db)
	assertSnapshotsEqual(t, fmt.Sprintf("step %d state", step), actual, model.stateFor(model.head))
	tree, err := service.Tree(ctx, 1)
	if err != nil {
		t.Fatalf("tree: %v", err)
	}
	verifyTreeShape(t, tree, parents, model.head)
	if treeRedo(tree) != model.redo {
		t.Fatalf("step %d redo=%q want=%q", step, treeRedo(tree), model.redo)
	}
}

func mutateAndRecord(
	t *testing.T,
	ctx context.Context,
	db *database.DB,
	service *Service,
	rng *rand.Rand,
	model *undoModel,
	parents map[string]string,
	step int,
) {
	t.Helper()
	oldHead := model.head
	err := service.Capture(ctx, 1, 1, "test.mutate", fmt.Sprintf("step-%d", step), func() error {
		return randomMutation(ctx, db, rng, step)
	})
	if err != nil {
		t.Fatalf("step %d capture: %v", step, err)
	}
	after := snapshotActual(t, ctx, db)
	tree, err := service.Tree(ctx, 1)
	if err != nil {
		t.Fatalf("step %d tree: %v", step, err)
	}
	newID := ""
	for _, node := range tree.Nodes {
		if _, known := model.nodes[node.ID]; !known {
			if newID != "" {
				t.Fatalf("step %d multiple new nodes", step)
			}
			newID = node.ID
		}
	}
	if newID == "" {
		t.Fatalf("step %d mutation produced no undo node", step)
	}
	model.nodes[newID] = &modelNode{
		id: newID, parent: oldHead, order: len(model.order), state: after,
	}
	model.order = append(model.order, newID)
	parents[newID] = oldHead
	model.head = newID
	model.redo = ""
}

func undoStep(
	t *testing.T,
	ctx context.Context,
	db *database.DB,
	service *Service,
	model *undoModel,
	parents map[string]string,
	step int,
) {
	t.Helper()
	if model.head == "" {
		if _, err := service.Undo(ctx, 1, 1); !errors.Is(err, ErrConflict) {
			t.Fatalf("step %d undo root err=%v", step, err)
		}
		return
	}
	oldHead := model.head
	if _, err := service.Undo(ctx, 1, 1); err != nil {
		t.Fatalf("step %d undo: %v", step, err)
	}
	model.head = model.nodes[oldHead].parent
	model.redo = oldHead
	_ = db
	_ = parents
}

func redoStep(
	t *testing.T,
	ctx context.Context,
	db *database.DB,
	service *Service,
	model *undoModel,
	parents map[string]string,
	step int,
) {
	t.Helper()
	target := model.expectedRedo()
	if target == "" {
		if _, err := service.Redo(ctx, 1, 1); !errors.Is(err, ErrConflict) {
			t.Fatalf("step %d redo empty err=%v", step, err)
		}
		return
	}
	if _, err := service.Redo(ctx, 1, 1); err != nil {
		t.Fatalf("step %d redo: %v", step, err)
	}
	model.head = target
	model.redo = ""
	_ = db
	_ = parents
}

func checkoutRandom(
	t *testing.T,
	ctx context.Context,
	db *database.DB,
	service *Service,
	rng *rand.Rand,
	model *undoModel,
	parents map[string]string,
	step int,
) {
	t.Helper()
	target := ""
	if len(model.order) > 0 && rng.Intn(5) != 0 {
		target = model.order[rng.Intn(len(model.order))]
	}
	oldHead := model.head
	expectedRedo := model.expectedCheckoutRedo(oldHead, target)
	if _, err := service.Checkout(ctx, 1, 1, nodeIDPtr(target)); err != nil {
		t.Fatalf("step %d checkout %q: %v", step, target, err)
	}
	model.head = target
	model.redo = expectedRedo
	_ = db
	_ = parents
}

func TestUndoTreePruneKeepsComplexTreeAccurate(t *testing.T) {
	ctx := context.Background()
	db, service, repo := openUndoTestDB(t)
	rng := rand.New(rand.NewSource(99))
	root := snapshotActual(t, ctx, db)
	model := newUndoModel(root)
	parents := map[string]string{}
	expectedStates := map[string]Snapshot{"": root}

	buildUntil := 500
	for step := 0; len(model.nodes) < buildUntil; step++ {
		roll := rng.Intn(100)
		switch {
		case roll < 58 || model.head == "":
			mutateAndRecord(t, ctx, db, service, rng, model, parents, step)
			for id, node := range model.nodes {
				if _, seen := expectedStates[id]; !seen {
					expectedStates[id] = node.state
				}
			}
		case roll < 72:
			undoStep(t, ctx, db, service, model, parents, step)
		case roll < 82:
			redoStep(t, ctx, db, service, model, parents, step)
		default:
			checkoutRandom(t, ctx, db, service, rng, model, parents, step)
		}
		if len(model.nodes) >= buildUntil {
			break
		}
		tree, err := service.Tree(ctx, 1)
		if err != nil {
			t.Fatalf("build step %d tree: %v", step, err)
		}
		verifyTreeShape(t, tree, parents, model.head)
		actual := snapshotActual(t, ctx, db)
		assertSnapshotsEqual(
			t,
			fmt.Sprintf("build step %d", step),
			actual,
			model.stateFor(model.head),
		)
	}

	forks := 0
	for _, node := range model.nodes {
		if len(model.childrenOf(node.id)) > 1 {
			forks++
		}
	}
	if forks < 10 {
		t.Fatalf("complex tree only has %d fork nodes; want at least 10", forks)
	}

	// Force 60 more mutations so the 500-node cap prunes old forks and
	// reparents their descendants with composed patches.
	for index := 0; index < 60; index++ {
		step := 1000 + index
		oldHead := model.head
		err := service.Capture(
			ctx,
			1,
			1,
			"test.prune",
			fmt.Sprintf("prune-%d", index),
			func() error {
				return randomMutation(ctx, db, rng, step)
			},
		)
		if err != nil {
			t.Fatalf("prune capture %d: %v", index, err)
		}
		after := snapshotActual(t, ctx, db)
		tree, err := service.Tree(ctx, 1)
		if err != nil {
			t.Fatalf("prune tree %d: %v", index, err)
		}
		if len(tree.Nodes) != maxNodes {
			t.Fatalf("prune tree has %d nodes, want %d", len(tree.Nodes), maxNodes)
		}
		newID := findNewNode(t, tree, model.nodes, index)
		model.nodes[newID] = &modelNode{
			id:     newID,
			parent: oldHead,
			order:  len(model.order),
			state:  after,
		}
		model.order = append(model.order, newID)
		parents[newID] = oldHead
		expectedStates[newID] = after
		model.head = newID
		model.redo = ""
		assertSnapshotsEqual(
			t,
			fmt.Sprintf("prune step %d state", index),
			after,
			expectedStates[newID],
		)
		verifySurvivingTree(t, tree, model.head)
	}

	tree, err := service.Tree(ctx, 1)
	if err != nil {
		t.Fatalf("final tree: %v", err)
	}
	if len(tree.Nodes) != maxNodes {
		t.Fatalf("final node count=%d want=%d", len(tree.Nodes), maxNodes)
	}
	if treeHead(tree) == "" {
		t.Fatal("final head is empty")
	}
	surviving := make(map[string]bool, len(tree.Nodes))
	for _, node := range tree.Nodes {
		surviving[node.ID] = true
	}
	withPrunedAncestor := 0
	for _, node := range tree.Nodes {
		for current := model.nodes[node.ID].parent; current != ""; current = model.nodes[current].parent {
			if !surviving[current] {
				withPrunedAncestor++
				break
			}
		}
	}
	if withPrunedAncestor == 0 {
		t.Fatal("prune test did not reparent any surviving node below a pruned ancestor")
	}
	remainingForks := 0
	for _, node := range tree.Nodes {
		children := 0
		for _, other := range tree.Nodes {
			if other.ParentID != nil && *other.ParentID == node.ID {
				children++
			}
		}
		if children > 1 {
			remainingForks++
		}
	}
	if remainingForks < 10 {
		t.Fatalf("pruned tree only has %d surviving fork nodes; want at least 10", remainingForks)
	}

	samples := sampleNodes(tree.Nodes, 12)
	for _, node := range samples {
		want, ok := expectedStates[node.ID]
		if !ok {
			t.Fatalf("sample node %q missing expected snapshot", node.ID)
		}
		state, err := service.Checkout(ctx, 1, 1, nodeIDPtr(node.ID))
		if err != nil {
			t.Fatalf("checkout sample %q: %v", node.ID, err)
		}
		if treeHead(state) != node.ID {
			t.Fatalf("checkout head=%q want=%q", treeHead(state), node.ID)
		}
		actual := snapshotActual(t, ctx, db)
		assertSnapshotsEqual(t, "checkout sample "+node.ID, actual, want)
	}

	// Root checkout must walk the full surviving chain back to the initial state
	// even after old roots were pruned and their patches composed into children.
	if _, err := service.Checkout(ctx, 1, 1, nil); err != nil {
		t.Fatalf("checkout root: %v", err)
	}
	assertSnapshotsEqual(t, "checkout root", snapshotActual(t, ctx, db), root)

	// Walk forward to the newest surviving node and undo/redo once to check the
	// composed path still behaves like a normal chain.
	latest := tree.Nodes[len(tree.Nodes)-1].ID
	if _, err := service.Checkout(ctx, 1, 1, nodeIDPtr(latest)); err != nil {
		t.Fatalf("checkout latest: %v", err)
	}
	assertSnapshotsEqual(t, "checkout latest", snapshotActual(t, ctx, db), expectedStates[latest])
	state, err := repo.State(ctx, 1)
	if err != nil {
		t.Fatalf("state: %v", err)
	}
	if len(state.Nodes) != maxNodes {
		t.Fatalf("repository node count=%d want=%d", len(state.Nodes), maxNodes)
	}
}

func findNewNode(t *testing.T, tree TreeResponse, known map[string]*modelNode, index int) string {
	t.Helper()
	newID := ""
	for _, node := range tree.Nodes {
		if _, ok := known[node.ID]; ok {
			continue
		}
		if newID != "" {
			t.Fatalf("prune %d: multiple new nodes", index)
		}
		newID = node.ID
	}
	if newID == "" {
		t.Fatalf("prune %d: no new node", index)
	}
	return newID
}

func verifySurvivingTree(t *testing.T, tree TreeResponse, head string) {
	t.Helper()
	if treeHead(tree) != head {
		t.Fatalf("head=%q want=%q", treeHead(tree), head)
	}
	parents := make(map[string]string, len(tree.Nodes))
	byID := make(map[string]NodeResponse, len(tree.Nodes))
	for _, node := range tree.Nodes {
		parent := ""
		if node.ParentID != nil {
			parent = *node.ParentID
		}
		parents[node.ID] = parent
		byID[node.ID] = node
	}
	for _, node := range tree.Nodes {
		if node.ParentID != nil {
			if _, ok := byID[*node.ParentID]; !ok {
				t.Fatalf("node %q parent %q was pruned but not reparented", node.ID, *node.ParentID)
			}
		}
	}
	verifyTreeShape(t, tree, parents, head)
}

func sampleNodes(nodes []NodeResponse, limit int) []NodeResponse {
	if len(nodes) <= limit {
		return nodes
	}
	result := make([]NodeResponse, 0, limit)
	step := len(nodes) / limit
	for index := 0; index < len(nodes) && len(result) < limit; index += step {
		result = append(result, nodes[index])
	}
	return result
}
