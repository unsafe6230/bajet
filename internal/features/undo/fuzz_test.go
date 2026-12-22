package undo

import (
	"fmt"
	"testing"
	"time"
)

func FuzzDecodePatch(f *testing.F) {
	seeds := []string{
		`{}`,
		`{"accounts":[{"op":"delete","key":[1]}]}`,
		`{"transactions":[{"op":"upsert","key":[1],"row":{"id":1,"amount_minor":100}}]}`,
		`{"payees":[{"op":"upsert","key":["x"],"row":{"id":1,"name":"A"}}]}`,
		`{"target_snoozes":[{"op":"delete","key":[1,"2026-03"]}]}`,
		`{"budget_assignments":[{"op":"upsert","key":[1,"2026-01",1],"row":{"amount_minor":5}}]}`,
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		patch, err := decodePatch(raw)
		if err != nil {
			return
		}
		for table, ops := range patch {
			known := false
			for _, def := range undoTableDefs {
				if def.name == table {
					known = true
					break
				}
			}
			if !known {
				continue
			}
			for _, op := range ops {
				if op.Op != opDelete && op.Op != opUpsert {
					t.Fatalf("unexpected op %q", op.Op)
				}
				if rowOpKey(op) == "" {
					t.Fatal("empty encoded key")
				}
			}
		}
	})
}

func FuzzTreeResponse(f *testing.F) {
	f.Add([]byte{5, 1, 2, 3, 4, 5})
	f.Add([]byte{1, 0})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) == 0 {
			return
		}
		count := int(data[0]%20) + 1
		nodes := make([]Node, 0, count)
		for index := 0; index < count; index++ {
			node := Node{
				ID:        int64(index + 1),
				PublicID:  fmt.Sprintf("n%d", index+1),
				Depth:     int64(index),
				LabelKey:  "undo.action.test",
				CreatedAt: time.Unix(0, 0),
			}
			if index > 0 && len(data) > index+1 {
				parentIndex := int(data[index+1]) % index
				parentID := int64(parentIndex + 1)
				node.ParentID = &parentID
			}
			nodes = append(nodes, node)
		}
		state := State{Nodes: nodes}
		if len(data) > 1 && data[1]%3 != 0 {
			headID := int64(int(data[1])%count + 1)
			state.Head.HeadNodeID = &headID
		}
		tree := treeResponse(state)
		active := 0
		onPath := 0
		for _, node := range tree.Nodes {
			if node.Active {
				active++
			}
			if node.OnHeadPath {
				onPath++
			}
			if node.Depth < 0 {
				t.Fatalf("negative depth %d", node.Depth)
			}
		}
		if active > 1 {
			t.Fatalf("multiple active nodes: %d", active)
		}
		if state.Head.HeadNodeID != nil && active != 1 {
			t.Fatalf("head set but active=%d", active)
		}
		if state.Head.HeadNodeID == nil && active != 0 {
			t.Fatalf("no head but active=%d", active)
		}
		if state.Head.HeadNodeID != nil && onPath == 0 {
			t.Fatal("head set but no node on head path")
		}
	})
}

func TestComposePatchesUsesSecondOperationPerKey(t *testing.T) {
	first := Patch{
		"payees": {
			{Op: opUpsert, Key: []any{int64(1)}, Row: Row{"id": int64(1), "name": "A"}},
			{Op: opDelete, Key: []any{int64(2)}},
		},
	}
	second := Patch{
		"payees": {
			{Op: opUpsert, Key: []any{int64(1)}, Row: Row{"id": int64(1), "name": "B"}},
			{Op: opUpsert, Key: []any{int64(2)}, Row: Row{"id": int64(2), "name": "C"}},
		},
	}
	merged := composePatches(first, second)
	ops := merged["payees"]
	if len(ops) != 2 {
		t.Fatalf("ops=%+v", ops)
	}
	if ops[0].Op != opUpsert || ops[0].Row["name"] != "B" {
		t.Fatalf("key 1 not overridden: %+v", ops[0])
	}
	if ops[1].Op != opUpsert || ops[1].Row["name"] != "C" {
		t.Fatalf("key 2 not overridden: %+v", ops[1])
	}
}
