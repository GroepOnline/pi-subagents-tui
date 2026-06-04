package widget

import (
	"encoding/json"
	"testing"
)

func TestCinematicPayloadUnmarshal(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    CinematicPayload
		wantErr bool
	}{
		{
			name: "valid payload with one agent",
			input: `{
				"agents": [{"id":"a1","type":"executor","role":"builder","name":"Agent 1","description":"Builds things","status":"running","spinner":"|","duration":"1s","tokens":10,"turns":1,"progress":50,"activity":"Compiling..."}],
				"showActivityStream": true,
				"showTokenUsage": true,
				"showTurnProgress": true
			}`,
			want: CinematicPayload{
				Agents: []AgentInfo{
					{ID: "a1", Type: "executor", Role: "builder", Name: "Agent 1", Description: "Builds things", Status: "running", Spinner: "|", Duration: "1s", Tokens: 10, Turns: 1, Progress: 50, Activity: "Compiling..."},
				},
				ShowActivityStream: true,
				ShowTokenUsage:     true,
				ShowTurnProgress:   true,
			},
			wantErr: false,
		},
		{
			name:    "invalid json",
			input:   `{invalid}`,
			wantErr: true,
		},
		{
			name:    "empty payload",
			input:   `{}`,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got CinematicPayload
			err := json.Unmarshal([]byte(tt.input), &got)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Unmarshal() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr {
				if len(got.Agents) != len(tt.want.Agents) {
					t.Fatalf("Agents length = %v, want %v", len(got.Agents), len(tt.want.Agents))
				}
				if len(got.Agents) > 0 {
					if got.Agents[0].ID != tt.want.Agents[0].ID {
						t.Errorf("Agent ID = %v, want %v", got.Agents[0].ID, tt.want.Agents[0].ID)
					}
				}
			}
		})
	}
}
