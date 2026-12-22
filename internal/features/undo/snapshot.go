package undo

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

const (
	opDelete = "delete"
	opUpsert = "upsert"
)

type Row map[string]any

type TableRows map[string]Row

type Snapshot map[string]TableRows

type RowOp struct {
	Op  string `json:"op"`
	Key []any  `json:"key"`
	Row Row    `json:"row,omitempty"`
}

type Patch map[string][]RowOp

type tableDef struct {
	name    string
	pk      []string
	joinVia string
	orderBy string
}

var undoTableDefs = []tableDef{
	{name: "category_groups", pk: []string{"id"}, orderBy: "id"},
	{name: "categories", pk: []string{"id"}, orderBy: "id"},
	{name: "payees", pk: []string{"id"}, orderBy: "id"},
	{name: "accounts", pk: []string{"id"}, orderBy: "id"},
	{name: "transactions", pk: []string{"id"}, orderBy: "id"},
	{name: "transaction_splits", pk: []string{"id"}, orderBy: "id"},
	{name: "reconciliations", pk: []string{"id"}, orderBy: "id"},
	{name: "schedules", pk: []string{"id"}, orderBy: "id"},
	{name: "reminders", pk: []string{"id"}, orderBy: "id"},
	{
		name:    "budget_assignments",
		pk:      []string{"budget_id", "month", "category_id"},
		orderBy: "category_id, month",
	},
	{
		name: "category_targets", pk: []string{"id"}, orderBy: "t.id",
		joinVia: "JOIN categories c ON c.id = t.category_id",
	},
	{
		name:    "target_snoozes",
		pk:      []string{"category_id", "month"},
		orderBy: "t.category_id, t.month",
		joinVia: "JOIN categories c ON c.id = t.category_id",
	},
}

func snapshotBudget(ctx context.Context, q queryer, budgetID int64) (Snapshot, error) {
	snap := make(Snapshot, len(undoTableDefs))
	for _, def := range undoTableDefs {
		rows, err := snapshotTable(ctx, q, def, budgetID)
		if err != nil {
			return nil, fmt.Errorf("snapshot %s: %w", def.name, err)
		}
		snap[def.name] = rows
	}
	return snap, nil
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func snapshotTable(
	ctx context.Context,
	q queryer,
	def tableDef,
	budgetID int64,
) (TableRows, error) {
	query := fmt.Sprintf("SELECT * FROM %s WHERE budget_id = ? ORDER BY %s", def.name, def.orderBy)
	if def.joinVia != "" {
		query = fmt.Sprintf(
			"SELECT t.* FROM %s t %s WHERE c.budget_id = ? ORDER BY %s",
			def.name,
			def.joinVia,
			def.orderBy,
		)
	}
	rows, err := q.QueryContext(ctx, query, budgetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanRows(rows, def)
}

func scanRows(rows *sql.Rows, def tableDef) (TableRows, error) {
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	result := make(TableRows)
	for rows.Next() {
		row, err := scanRow(rows, columns)
		if err != nil {
			return nil, err
		}
		key, err := keyOf(row, def.pk)
		if err != nil {
			return nil, err
		}
		result[key] = row
	}
	return result, rows.Err()
}

func scanRow(rows *sql.Rows, columns []string) (Row, error) {
	values := make([]any, len(columns))
	pointers := make([]any, len(columns))
	for i := range values {
		pointers[i] = &values[i]
	}
	if err := rows.Scan(pointers...); err != nil {
		return nil, err
	}
	row := make(Row, len(columns))
	for i, column := range columns {
		row[column] = normalizeValue(values[i])
	}
	return row, nil
}

func normalizeValue(value any) any {
	switch typed := value.(type) {
	case []byte:
		return string(typed)
	case int:
		return int64(typed)
	case int32:
		return int64(typed)
	case float32:
		return float64(typed)
	default:
		return value
	}
}

func keyOf(row Row, pk []string) (string, error) {
	values := make([]any, len(pk))
	for i, column := range pk {
		values[i] = row[column]
	}
	encoded, err := json.Marshal(values)
	return string(encoded), err
}

func diffSnapshots(from, to Snapshot) (Patch, error) {
	patch := make(Patch)
	for _, def := range undoTableDefs {
		ops, err := diffTable(def, from[def.name], to[def.name])
		if err != nil {
			return nil, err
		}
		if len(ops) > 0 {
			patch[def.name] = ops
		}
	}
	return patch, nil
}

func diffTable(def tableDef, from, to TableRows) ([]RowOp, error) {
	keys := unionKeys(from, to)
	var ops []RowOp
	for _, key := range keys {
		fromRow, inFrom := from[key]
		toRow, inTo := to[key]
		op, changed, err := diffRow(def, fromRow, toRow, inFrom, inTo)
		if err != nil {
			return nil, err
		}
		if changed {
			ops = append(ops, op)
		}
	}
	return ops, nil
}

func diffRow(def tableDef, fromRow, toRow Row, inFrom, inTo bool) (RowOp, bool, error) {
	if inTo && inFrom && reflect.DeepEqual(fromRow, toRow) {
		return RowOp{}, false, nil
	}
	if inTo {
		return RowOp{Op: opUpsert, Key: pkValues(toRow, def.pk), Row: toRow}, true, nil
	}
	return RowOp{Op: opDelete, Key: pkValues(fromRow, def.pk)}, true, nil
}

func unionKeys(from, to TableRows) []string {
	seen := make(map[string]struct{}, len(from)+len(to))
	keys := make([]string, 0, len(from)+len(to))
	add := func(table TableRows) {
		for key := range table {
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			keys = append(keys, key)
		}
	}
	add(from)
	add(to)
	sort.Strings(keys)
	return keys
}

func pkValues(row Row, pk []string) []any {
	values := make([]any, len(pk))
	for i, col := range pk {
		values[i] = row[col]
	}
	return values
}

func applyPatch(ctx context.Context, tx *sql.Tx, patch Patch) error {
	if _, err := tx.ExecContext(ctx, "PRAGMA defer_foreign_keys = ON"); err != nil {
		return err
	}
	for _, def := range undoTableDefs {
		if err := applyTablePatch(ctx, tx, def, patch[def.name]); err != nil {
			return fmt.Errorf("apply %s: %w", def.name, err)
		}
	}
	return nil
}

func applyTablePatch(ctx context.Context, tx *sql.Tx, def tableDef, ops []RowOp) error {
	for _, op := range ops {
		if op.Op == opDelete {
			if err := deleteRow(ctx, tx, def, op.Key); err != nil {
				return err
			}
		}
	}
	for _, op := range ops {
		if op.Op == opUpsert {
			if err := upsertRow(ctx, tx, def, op.Row); err != nil {
				return err
			}
		}
	}
	return nil
}

func deleteRow(ctx context.Context, tx *sql.Tx, def tableDef, key []any) error {
	query, args := deleteStatement(def, key)
	_, err := tx.ExecContext(ctx, query, args...)
	return err
}

func deleteStatement(def tableDef, key []any) (string, []any) {
	clauses := make([]string, len(def.pk))
	args := make([]any, len(def.pk))
	for i, column := range def.pk {
		clauses[i] = quoteIdent(column) + " = ?"
		if i < len(key) {
			args[i] = normalizeKeyArg(key[i])
		}
	}
	query := fmt.Sprintf(
		"DELETE FROM %s WHERE %s",
		quoteIdent(def.name),
		strings.Join(clauses, " AND "),
	)
	return query, args
}

func upsertRow(ctx context.Context, tx *sql.Tx, def tableDef, row Row) error {
	query, args := upsertStatement(def, row)
	_, err := tx.ExecContext(ctx, query, args...)
	return err
}

func upsertStatement(def tableDef, row Row) (string, []any) {
	columns := sortedColumns(row)
	placeholders := make([]string, len(columns))
	args := make([]any, len(columns))
	for i, column := range columns {
		placeholders[i] = "?"
		args[i] = normalizeKeyArg(row[column])
	}
	updates := nonKeyUpdates(columns, def.pk)
	if len(updates) == 0 {
		updates = []string{quoteIdent(def.pk[0]) + " = excluded." + quoteIdent(def.pk[0])}
	}
	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s) ON CONFLICT (%s) DO UPDATE SET %s",
		quoteIdent(def.name),
		quoteColumnList(columns),
		strings.Join(placeholders, ", "),
		quoteColumnList(def.pk),
		strings.Join(updates, ", "),
	)
	return query, args
}

func sortedColumns(row Row) []string {
	columns := make([]string, 0, len(row))
	for column := range row {
		columns = append(columns, column)
	}
	sort.Strings(columns)
	return columns
}

func nonKeyUpdates(columns, pk []string) []string {
	keys := make(map[string]struct{}, len(pk))
	for _, column := range pk {
		keys[column] = struct{}{}
	}
	updates := make([]string, 0, len(columns))
	for _, column := range columns {
		if _, ok := keys[column]; ok {
			continue
		}
		quoted := quoteIdent(column)
		updates = append(updates, quoted+" = excluded."+quoted)
	}
	return updates
}

func quoteColumnList(columns []string) string {
	quoted := make([]string, len(columns))
	for i, column := range columns {
		quoted[i] = quoteIdent(column)
	}
	return strings.Join(quoted, ", ")
}

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func normalizeKeyArg(value any) any {
	switch typed := value.(type) {
	case json.Number:
		parsed, err := strconv.ParseInt(string(typed), 10, 64)
		if err == nil {
			return parsed
		}
		float, err := strconv.ParseFloat(string(typed), 64)
		if err == nil {
			return float
		}
		return string(typed)
	case float64:
		if typed == float64(int64(typed)) {
			return int64(typed)
		}
		return typed
	default:
		return value
	}
}

func composeEncodedPatches(first, second string) (string, error) {
	firstPatch, err := decodePatch(first)
	if err != nil {
		return "", err
	}
	secondPatch, err := decodePatch(second)
	if err != nil {
		return "", err
	}
	return encodePatch(composePatches(firstPatch, secondPatch))
}

func composePatches(first, second Patch) Patch {
	merged := make(Patch)
	for _, def := range undoTableDefs {
		ops := mergeTableOps(first[def.name], second[def.name])
		if len(ops) > 0 {
			merged[def.name] = ops
		}
	}
	return merged
}

func mergeTableOps(first, second []RowOp) []RowOp {
	byKey := make(map[string]RowOp, len(first)+len(second))
	for _, op := range first {
		byKey[rowOpKey(op)] = op
	}
	for _, op := range second {
		byKey[rowOpKey(op)] = op
	}
	keys := make([]string, 0, len(byKey))
	for key := range byKey {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	ops := make([]RowOp, 0, len(keys))
	for _, key := range keys {
		ops = append(ops, byKey[key])
	}
	return ops
}

func rowOpKey(op RowOp) string {
	encoded, err := json.Marshal(op.Key)
	if err != nil {
		return ""
	}
	return string(encoded)
}

func encodePatch(patch Patch) (string, error) {
	encoded, err := json.Marshal(patch)
	return string(encoded), err
}

func decodePatch(raw string) (Patch, error) {
	decoder := json.NewDecoder(bytes.NewBufferString(raw))
	decoder.UseNumber()
	var patch Patch
	if err := decoder.Decode(&patch); err != nil {
		return nil, err
	}
	if err := validatePatch(patch); err != nil {
		return nil, err
	}
	for _, ops := range patch {
		for i := range ops {
			for col, val := range ops[i].Row {
				ops[i].Row[col] = normalizeKeyArg(val)
			}
			for j, val := range ops[i].Key {
				ops[i].Key[j] = normalizeKeyArg(val)
			}
		}
	}
	return patch, nil
}

func validatePatch(patch Patch) error {
	for table, ops := range patch {
		def, ok := tableDefByName(table)
		if !ok {
			return fmt.Errorf("unknown undo table %q", table)
		}
		for _, op := range ops {
			if err := validateRowOp(def, op); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateRowOp(def tableDef, op RowOp) error {
	if op.Op != opDelete && op.Op != opUpsert {
		return fmt.Errorf("invalid undo op %q", op.Op)
	}
	if len(op.Key) != len(def.pk) {
		return fmt.Errorf(
			"undo key for %s has %d columns, want %d",
			def.name,
			len(op.Key),
			len(def.pk),
		)
	}
	if op.Op == opDelete {
		return nil
	}
	for _, column := range def.pk {
		if _, ok := op.Row[column]; !ok {
			return fmt.Errorf("undo row for %s missing key %q", def.name, column)
		}
	}
	return nil
}

func tableDefByName(name string) (tableDef, bool) {
	for _, def := range undoTableDefs {
		if def.name == name {
			return def, true
		}
	}
	return tableDef{}, false
}
