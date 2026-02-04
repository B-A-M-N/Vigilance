package client

// VigilanceReport is the structure expected by the Vigilance server's /track endpoint
type VigilanceReport struct {
	ID          string         `json:"id"`
	AgentID     string         `json:"agent_id"`
	SessionID   string         `json:"session_id"`
	AgentType   string         `json:"agent_type"`
	Environment string         `json:"environment"`
	Action      string         `json:"action"`
	Label       string         `json:"label"`
	Reasoning   string         `json:"reasoning"`
	Strength    float64        `json:"strength"`
	Confidence  float64        `json:"confidence"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

// VigilanceClient is a helper for agents to report their intent to an MCP server or via HTTP.
type VigilanceClient struct {
	AgentID   string
	SessionID string
}

func NewVigilanceClient(agentID, sessionID string) *VigilanceClient {
	return &VigilanceClient{
		AgentID:   agentID,
		SessionID: sessionID,
	}
}

// MapToMCP converts a report into the arguments map required for the MCP tool call.
func (c *VigilanceClient) MapToMCP(id, agentType, env, action, label, reasoning string, strength, confidence float64, metadata map[string]any) map[string]any {
	args := map[string]any{
		"id":          id,
		"agent_id":    c.AgentID,
		"session_id":  c.SessionID,
		"agent_type":  agentType,
		"environment": env,
		"action":      action,
		"label":       label,
		"reasoning":   reasoning,
		"strength":    strength,
		"confidence":  confidence,
	}
	if metadata != nil {
		args["metadata"] = metadata
	}
	return args
}

func (c *VigilanceClient) NewReport(id, agentType, env, action, label, reasoning string) VigilanceReport {
	return VigilanceReport{
		ID:          id,
		AgentID:     c.AgentID,
		SessionID:   c.SessionID,
		AgentType:   agentType,
		Environment: env,
		Action:      action,
		Label:       label,
		Reasoning:   reasoning,
		Strength:    0.5,
		Confidence:  1.0,
		Metadata:    make(map[string]any),
	}
}
