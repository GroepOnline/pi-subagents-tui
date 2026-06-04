package widget

// AgentInfo represents a single agent in the cinematic dashboard.
type AgentInfo struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Role        string `json:"role"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Spinner     string `json:"spinner"`
	Duration    string `json:"duration"`
	Tokens      int    `json:"tokens"`
	Turns       int    `json:"turns"`
	Progress    int    `json:"progress"`
	Activity    string `json:"activity,omitempty"`
}

// CinematicPayload represents the JSON structure we expect from the Node.js extension.
type CinematicPayload struct {
	Agents            []AgentInfo `json:"agents"`
	ShowActivityStream bool       `json:"showActivityStream"`
	ShowTokenUsage     bool       `json:"showTokenUsage"`
	ShowTurnProgress   bool       `json:"showTurnProgress"`
}
