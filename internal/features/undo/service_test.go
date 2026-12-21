package undo

import (
	"testing"
	"time"
)

func TestDiffSnapshotsRoundTrip(t *testing.T) {
	before := Snapshot{
		"accounts": {
			"[1]": {"id": int64(1), "name": "Tunai", "is_closed": int64(0)},
		},
	}
	after := Snapshot{
		"accounts": {
			"[1]": {"id": int64(1), "name": "Dompet", "is_closed": int64(0)},
			"[2]": {"id": int64(2), "name": "Bank", "is_closed": int64(0)},
		},
	}
	forward, err := diffSnapshots(before, after)
	if err != nil {
		t.Fatalf("diff forward: %v", err)
	}
	raw, err := encodePatch(forward)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	decoded, err := decodePatch(raw)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(decoded["accounts"]) != 2 {
		t.Fatalf("expected two account ops, got %d", len(decoded["accounts"]))
	}
}

func TestLabelKey(t *testing.T) {
	if got := labelKey("transaction.create"); got != "undo.action.transactionCreate" {
		t.Fatalf("unexpected label key %q", got)
	}
}

func TestRedoTargetFallback(t *testing.T) {
	parent := int64(1)
	redoCandidate := Node{ID: 2, ParentID: &parent}
	state := State{
		Head:  Head{HeadNodeID: &parent},
		Nodes: []Node{{ID: 1}, redoCandidate},
	}
	target, err := redoTarget(state)
	if err != nil {
		t.Fatalf("redo target: %v", err)
	}
	if target.ID != 2 {
		t.Fatalf("expected child 2, got %d", target.ID)
	}
}

func TestTreeResponseUsesPublicIDs(t *testing.T) {
	state := State{
		Head: Head{HeadNodeID: ptr(int64(2))},
		Nodes: []Node{
			{
				ID:        1,
				PublicID:  "a",
				Depth:     0,
				LabelKey:  "undo.action.one",
				CreatedAt: time.Unix(0, 0),
			},
			{
				ID:        2,
				PublicID:  "b",
				ParentID:  ptr(int64(1)),
				Depth:     1,
				LabelKey:  "undo.action.two",
				CreatedAt: time.Unix(0, 0),
			},
		},
	}
	tree := treeResponse(state)
	if tree.HeadID == nil || *tree.HeadID != "b" {
		t.Fatalf("head id not b: %+v", tree.HeadID)
	}
	if tree.Nodes[1].ParentID == nil || *tree.Nodes[1].ParentID != "a" {
		t.Fatalf("parent id not a: %+v", tree.Nodes[1].ParentID)
	}
	if !tree.Nodes[1].Active || !tree.Nodes[0].OnHeadPath {
		t.Fatalf("path flags wrong: %+v", tree.Nodes)
	}
}

func ptr(value int64) *int64 { return &value }
