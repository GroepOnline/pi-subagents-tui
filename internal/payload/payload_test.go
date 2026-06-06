package payload

import (
	"testing"
)

func TestBuildAgentTree_Flat(t *testing.T) {
	agents := []AgentInfo{
		{ID: "a", Name: "Agent A"},
		{ID: "b", Name: "Agent B"},
		{ID: "c", Name: "Agent C"},
	}
	tree := BuildAgentTree(agents)
	if len(tree) != 3 {
		t.Fatalf("expected 3 root nodes, got %d", len(tree))
	}
	if tree[0].Agent.ID != "a" {
		t.Errorf("expected a, got %s", tree[0].Agent.ID)
	}
	if len(tree[0].Children) != 0 {
		t.Errorf("expected 0 children, got %d", len(tree[0].Children))
	}
}

func TestBuildAgentTree_Hierarchy(t *testing.T) {
	agents := []AgentInfo{
		{ID: "root", Name: "Root"},
		{ID: "child1", Name: "Child 1", ParentID: "root"},
		{ID: "child2", Name: "Child 2", ParentID: "root"},
		{ID: "grandchild", Name: "Grandchild", ParentID: "child1"},
	}
	tree := BuildAgentTree(agents)
	if len(tree) != 1 {
		t.Fatalf("expected 1 root, got %d", len(tree))
	}
	if tree[0].Agent.ID != "root" {
		t.Errorf("expected root, got %s", tree[0].Agent.ID)
	}
	if len(tree[0].Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(tree[0].Children))
	}
	if tree[0].Children[0].Agent.ID != "child1" {
		t.Errorf("expected child1, got %s", tree[0].Children[0].Agent.ID)
	}
	if tree[0].Children[1].Agent.ID != "child2" {
		t.Errorf("expected child2, got %s", tree[0].Children[1].Agent.ID)
	}
	if len(tree[0].Children[0].Children) != 1 {
		t.Fatalf("expected 1 grandchild, got %d", len(tree[0].Children[0].Children))
	}
	if tree[0].Children[0].Children[0].Agent.ID != "grandchild" {
		t.Errorf("expected grandchild, got %s", tree[0].Children[0].Children[0].Agent.ID)
	}
	if tree[0].Children[0].Depth != 1 {
		t.Errorf("expected depth 1, got %d", tree[0].Children[0].Depth)
	}
	if tree[0].Children[0].Children[0].Depth != 2 {
		t.Errorf("expected depth 2, got %d", tree[0].Children[0].Children[0].Depth)
	}
}

func TestBuildAgentTree_SelfReference(t *testing.T) {
	agents := []AgentInfo{
		{ID: "self", Name: "Self-referencing", ParentID: "self"},
	}
	tree := BuildAgentTree(agents)
	if len(tree) != 1 {
		t.Fatalf("expected 1 node, got %d", len(tree))
	}
	if tree[0].Agent.ID != "self" {
		t.Errorf("expected self, got %s", tree[0].Agent.ID)
	}
	if len(tree[0].Children) != 0 {
		t.Errorf("expected 0 children (self-reference skipped), got %d", len(tree[0].Children))
	}
}

func TestBuildAgentTree_Circular(t *testing.T) {
	agents := []AgentInfo{
		{ID: "a", Name: "A", ParentID: "b"},
		{ID: "b", Name: "B", ParentID: "a"},
	}
	tree := BuildAgentTree(agents)
	if len(tree) != 2 {
		t.Fatalf("expected 2 root nodes (orphaned), got %d", len(tree))
	}
}

func TestBuildAgentTree_Empty(t *testing.T) {
	tree := BuildAgentTree(nil)
	if tree != nil {
		t.Errorf("expected nil for empty input, got %v", tree)
	}
	tree = BuildAgentTree([]AgentInfo{})
	if tree != nil {
		t.Errorf("expected nil for empty slice, got %v", tree)
	}
}

func TestBuildAgentTree_LastChildFlag(t *testing.T) {
	agents := []AgentInfo{
		{ID: "root", Name: "Root"},
		{ID: "a", Name: "A", ParentID: "root"},
		{ID: "b", Name: "B", ParentID: "root"},
		{ID: "c", Name: "C", ParentID: "root"},
	}
	tree := BuildAgentTree(agents)
	if len(tree[0].Children) != 3 {
		t.Fatalf("expected 3 children, got %d", len(tree[0].Children))
	}
	if tree[0].Children[0].IsLast {
		t.Error("first child should not be last")
	}
	if tree[0].Children[1].IsLast {
		t.Error("second child should not be last")
	}
	if !tree[0].Children[2].IsLast {
		t.Error("third child should be last")
	}
}

func TestComputeStats_Basic(t *testing.T) {
	agents := []AgentInfo{
		{ID: "a", Status: "running", Tokens: 100, DurationMs: 5000},
		{ID: "b", Status: "completed", Tokens: 200, DurationMs: 10000},
		{ID: "c", Status: "error", Tokens: 50, DurationMs: 3000},
		{ID: "d", Status: "queued"},
	}
	stats := ComputeStats(agents)
	if stats.TotalAgents != 4 {
		t.Errorf("TotalAgents: want 4, got %d", stats.TotalAgents)
	}
	if stats.ActiveAgents != 1 {
		t.Errorf("ActiveAgents: want 1, got %d", stats.ActiveAgents)
	}
	if stats.CompletedCount != 1 {
		t.Errorf("CompletedCount: want 1, got %d", stats.CompletedCount)
	}
	if stats.FailedCount != 1 {
		t.Errorf("FailedCount: want 1, got %d", stats.FailedCount)
	}
	if stats.QueuedCount != 1 {
		t.Errorf("QueuedCount: want 1, got %d", stats.QueuedCount)
	}
	if stats.TotalTokens != 350 {
		t.Errorf("TotalTokens: want 350, got %d", stats.TotalTokens)
	}
	if stats.TotalDurationMs != 18000 {
		t.Errorf("TotalDurationMs: want 18000, got %d", stats.TotalDurationMs)
	}
	if stats.SuccessRate != 50.0 {
		t.Errorf("SuccessRate: want 50.0, got %.1f", stats.SuccessRate)
	}
}

func TestComputeStats_Empty(t *testing.T) {
	stats := ComputeStats(nil)
	if stats.TotalAgents != 0 {
		t.Errorf("TotalAgents: want 0, got %d", stats.TotalAgents)
	}
	if stats.SuccessRate != 0 {
		t.Errorf("SuccessRate: want 0, got %.1f", stats.SuccessRate)
	}
}

func TestComputeStats_AllComplete(t *testing.T) {
	agents := []AgentInfo{
		{ID: "a", Status: "completed"},
		{ID: "b", Status: "completed"},
	}
	stats := ComputeStats(agents)
	if stats.CompletedCount != 2 {
		t.Errorf("CompletedCount: want 2, got %d", stats.CompletedCount)
	}
	if stats.SuccessRate != 100.0 {
		t.Errorf("SuccessRate: want 100.0, got %.1f", stats.SuccessRate)
	}
}

func TestGroups(t *testing.T) {
	agents := []AgentInfo{
		{ID: "a", GroupID: "g1"},
		{ID: "b", GroupID: "g1"},
		{ID: "c", GroupID: "g2"},
		{ID: "d"},
	}
	groups := Groups(agents)
	if len(groups) != 2 {
		t.Fatalf("expected 2 groups, got %d", len(groups))
	}
}

func TestSwarms(t *testing.T) {
	agents := []AgentInfo{
		{ID: "a", SwarmID: "s1"},
		{ID: "b", SwarmID: "s1"},
		{ID: "c"},
	}
	swarms := Swarms(agents)
	if len(swarms) != 1 {
		t.Fatalf("expected 1 swarm, got %d", len(swarms))
	}
	if swarms[0] != "s1" {
		t.Errorf("expected s1, got %s", swarms[0])
	}
}
