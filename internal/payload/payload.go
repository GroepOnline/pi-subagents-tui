// Package payload handles JSON deserialization, validation, and tree-building
// for the cinematic dashboard data from the pi-agent-orchestrator.
package payload

import "sort"

// AgentInfo represents a single agent in the cinematic dashboard.
// Fully compatible with the pi-agent-orchestrator AgentRecord / AgentDetails model.
type AgentInfo struct {
	ID          string   `json:"id"`
	Role        string   `json:"role"`
	Type        string   `json:"type"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Status      string   `json:"status"`
	Tokens      int      `json:"tokens"`
	Turns       int      `json:"turns"`
	MaxTurns    int      `json:"maxTurns,omitempty"`
	Progress    int      `json:"progress"`
	Activity    string   `json:"activity,omitempty"`
	Spinner     string   `json:"spinner"`
	Duration    string   `json:"duration"`
	DurationMs  int64    `json:"durationMs,omitempty"`
	ToolUses    int      `json:"toolUses,omitempty"`
	Error       string   `json:"error,omitempty"`
	ParentID    string   `json:"parentId,omitempty"`
	ModelName   string   `json:"modelName,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	SpawnedAt   int64    `json:"spawnedAt,omitempty"`
	StartedAt   int64    `json:"startedAt,omitempty"`
	CompletedAt int64    `json:"completedAt,omitempty"`
	GroupID     string   `json:"groupId,omitempty"`
	SwarmID     string   `json:"swarmId,omitempty"`
}

// CinematicPayload represents the JSON structure from the pi-agent-orchestrator.
type CinematicPayload struct {
	Agents            []AgentInfo `json:"agents"`
	ShowActivityStream bool       `json:"showActivityStream"`
	ShowTokenUsage     bool       `json:"showTokenUsage"`
	ShowTurnProgress   bool       `json:"showTurnProgress"`
}

// AgentNode is an agent with its children resolved for tree rendering.
type AgentNode struct {
	Agent    AgentInfo
	Children []*AgentNode
	Depth    int
	IsLast   bool // Last child at this depth
}

// BuildAgentTree constructs a parent-child tree from a flat agent list.
// Root nodes are agents with no parent, parent not in list, or self-referencing/circular parents.
func BuildAgentTree(agents []AgentInfo) []*AgentNode {
	if len(agents) == 0 {
		return nil
	}

	byID := make(map[string]*AgentInfo, len(agents))
	for i := range agents {
		byID[agents[i].ID] = &agents[i]
	}

	children := make(map[string][]string)
	for _, a := range agents {
		if a.ParentID != "" && a.ParentID != a.ID {
			if _, exists := byID[a.ParentID]; exists {
				children[a.ParentID] = append(children[a.ParentID], a.ID)
			}
		}
	}

	// Track placed agents during tree construction
	placed := make(map[string]bool)

	// Collect root nodes (no parent, parent not in list, or self-reference)
	var roots []*AgentNode
	for i := range agents {
		a := &agents[i]
		isRoot := a.ParentID == "" || a.ParentID == a.ID
		if !isRoot {
			if _, exists := byID[a.ParentID]; !exists {
				isRoot = true
			}
		}
		if isRoot {
			node := buildNode(a, children, byID, 0, placed)
			roots = append(roots, node)
		}
	}

	// Any agents not placed (circular references) become additional leaf roots
	for i := range agents {
		if !placed[agents[i].ID] {
			placed[agents[i].ID] = true
			node := &AgentNode{
				Agent: agents[i],
				Depth: 0,
			}
			roots = append(roots, node)
		}
	}

	// Sort roots by ID for stability
	sort.Slice(roots, func(i, j int) bool {
		return roots[i].Agent.ID < roots[j].Agent.ID
	})

	return roots
}

func buildNode(agent *AgentInfo, children map[string][]string, byID map[string]*AgentInfo, depth int, placed map[string]bool) *AgentNode {
	placed[agent.ID] = true
	node := &AgentNode{
		Agent: *agent,
		Depth: depth,
	}

	// Safety: prevent infinite recursion from circular parent references
	if depth > 100 {
		return node
	}

	childIDs := children[agent.ID]
	for i, childID := range childIDs {
		if placed[childID] {
			// Skip already-placed children (cycle prevention)
			continue
		}
		if child, ok := byID[childID]; ok {
			childNode := buildNode(child, children, byID, depth+1, placed)
			childNode.IsLast = i == len(childIDs)-1
			node.Children = append(node.Children, childNode)
		}
	}

	return node
}

// SummaryStats computes aggregate statistics for the agent swarm.
type SummaryStats struct {
	TotalAgents    int
	ActiveAgents   int
	CompletedCount int
	FailedCount    int
	QueuedCount    int
	OtherCount     int
	TotalTokens    int
	TotalToolUses  int
	SuccessRate    float64
	TotalDurationMs int64
}

// ComputeStats calculates summary statistics from agent list.
func ComputeStats(agents []AgentInfo) SummaryStats {
	s := SummaryStats{TotalAgents: len(agents)}
	for _, a := range agents {
		switch a.Status {
		case "running":
			s.ActiveAgents++
		case "completed":
			s.CompletedCount++
		case "error", "failed":
			s.FailedCount++
		case "queued", "pending":
			s.QueuedCount++
		default:
			s.OtherCount++
		}
		s.TotalTokens += a.Tokens
		s.TotalToolUses += a.ToolUses
		s.TotalDurationMs += a.DurationMs
	}
	if s.CompletedCount+s.FailedCount > 0 {
		s.SuccessRate = float64(s.CompletedCount) / float64(s.CompletedCount+s.FailedCount) * 100
	} else if s.CompletedCount > 0 {
		s.SuccessRate = 100
	}
	return s
}

// Groups returns unique group IDs from the agent list.
func Groups(agents []AgentInfo) []string {
	seen := make(map[string]bool)
	var groups []string
	for _, a := range agents {
		if a.GroupID != "" && !seen[a.GroupID] {
			seen[a.GroupID] = true
			groups = append(groups, a.GroupID)
		}
	}
	return groups
}

// Swarms returns unique swarm IDs from the agent list.
func Swarms(agents []AgentInfo) []string {
	seen := make(map[string]bool)
	var swarms []string
	for _, a := range agents {
		if a.SwarmID != "" && !seen[a.SwarmID] {
			seen[a.SwarmID] = true
			swarms = append(swarms, a.SwarmID)
		}
	}
	return swarms
}
