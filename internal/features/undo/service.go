package undo

import (
	"context"
	"strings"
	"sync"
	"time"
)

type Service struct {
	repo Repository
	now  func() time.Time
	mu   sync.Mutex
}

func NewService(repo Repository, now func() time.Time) *Service {
	return &Service{repo: repo, now: now}
}

func (s *Service) Capture(
	ctx context.Context,
	budgetID, actorID int64,
	action, target string,
	run func() error,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	before, err := s.repo.Snapshot(ctx, budgetID)
	if err != nil {
		return err
	}
	if err := run(); err != nil {
		return err
	}
	after, err := s.repo.Snapshot(ctx, budgetID)
	if err != nil {
		return err
	}
	inverse, err := diffSnapshots(after, before)
	if err != nil {
		return err
	}
	forward, err := diffSnapshots(before, after)
	if err != nil {
		return err
	}
	if len(forward) == 0 {
		return nil
	}
	return s.record(ctx, budgetID, actorID, action, target, inverse, forward)
}

func (s *Service) record(
	ctx context.Context,
	budgetID, actorID int64,
	action, target string,
	inverse, forward Patch,
) error {
	inverseRaw, err := encodePatch(inverse)
	if err != nil {
		return err
	}
	forwardRaw, err := encodePatch(forward)
	if err != nil {
		return err
	}
	_, err = s.repo.Record(ctx, RecordInput{
		BudgetID:     budgetID,
		ActorUserID:  actorID,
		Action:       action,
		LabelKey:     labelKey(action),
		LabelParams:  "{}",
		Target:       target,
		InversePatch: inverseRaw,
		ForwardPatch: forwardRaw,
		CreatedAt:    s.now(),
	})
	return err
}

func labelKey(action string) string {
	parts := strings.Split(action, ".")
	for i := 1; i < len(parts); i++ {
		if parts[i] == "" {
			continue
		}
		parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
	}
	return "undo.action." + strings.Join(parts, "")
}

func (s *Service) Tree(ctx context.Context, budgetID int64) (TreeResponse, error) {
	state, err := s.repo.State(ctx, budgetID)
	if err != nil {
		return TreeResponse{}, err
	}
	return treeResponse(state), nil
}

func (s *Service) Undo(ctx context.Context, budgetID, actorID int64) (TreeResponse, error) {
	state, err := s.repo.Undo(ctx, budgetID, actorID, s.now())
	if err != nil {
		return TreeResponse{}, err
	}
	return treeResponse(state), nil
}

func (s *Service) Redo(ctx context.Context, budgetID, actorID int64) (TreeResponse, error) {
	state, err := s.repo.Redo(ctx, budgetID, actorID, s.now())
	if err != nil {
		return TreeResponse{}, err
	}
	return treeResponse(state), nil
}

func (s *Service) Checkout(
	ctx context.Context,
	budgetID, actorID int64,
	targetID *string,
) (TreeResponse, error) {
	state, err := s.repo.Checkout(ctx, budgetID, actorID, targetID, s.now())
	if err != nil {
		return TreeResponse{}, err
	}
	return treeResponse(state), nil
}

func treeResponse(state State) TreeResponse {
	publicByID := make(map[int64]string, len(state.Nodes))
	byID := make(map[int64]Node, len(state.Nodes))
	for _, node := range state.Nodes {
		publicByID[node.ID] = node.PublicID
		byID[node.ID] = node
	}
	headPath := headPathSet(state, byID)
	response := TreeResponse{Nodes: make([]NodeResponse, 0, len(state.Nodes))}
	if state.Head.HeadNodeID != nil {
		id := publicByID[*state.Head.HeadNodeID]
		response.HeadID = &id
	}
	if state.Head.RedoChildID != nil {
		id := publicByID[*state.Head.RedoChildID]
		response.RedoID = &id
	}
	for _, node := range state.Nodes {
		depth := nodeDepth(node, byID)
		response.Nodes = append(
			response.Nodes,
			nodeResponse(node, state.Head.HeadNodeID, publicByID, headPath, depth),
		)
	}
	return response
}

func headPathSet(state State, byID map[int64]Node) map[int64]struct{} {
	path := map[int64]struct{}{}
	for id := state.Head.HeadNodeID; id != nil; {
		node, ok := byID[*id]
		if !ok {
			break
		}
		path[node.ID] = struct{}{}
		id = node.ParentID
	}
	return path
}

func nodeDepth(node Node, byID map[int64]Node) int {
	depth := 0
	seen := map[int64]struct{}{node.ID: {}}
	for id := node.ParentID; id != nil; {
		if _, ok := seen[*id]; ok {
			break
		}
		seen[*id] = struct{}{}
		parent, ok := byID[*id]
		if !ok {
			break
		}
		depth++
		id = parent.ParentID
	}
	return depth
}

func nodeResponse(
	node Node,
	headID *int64,
	publicByID map[int64]string,
	path map[int64]struct{},
	depth int,
) NodeResponse {
	var parentID *string
	if node.ParentID != nil {
		id := publicByID[*node.ParentID]
		parentID = &id
	}
	_, onPath := path[node.ID]
	return NodeResponse{
		ID:          node.PublicID,
		ParentID:    parentID,
		Action:      node.Action,
		LabelKey:    node.LabelKey,
		LabelParams: parseLabelParams(node.LabelParams),
		Target:      node.Target,
		CreatedAt:   node.CreatedAt.UTC().Format(time.RFC3339),
		Depth:       depth,
		Active:      headID != nil && node.ID == *headID,
		OnHeadPath:  onPath,
	}
}
