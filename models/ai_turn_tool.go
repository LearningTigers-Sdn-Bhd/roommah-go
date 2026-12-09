package models

type AITurnTool struct {
	ID        int64  `json:"id"`
	AITurnID  int64  `json:"ai_turn_id" db:"ai_turn_id"`
	Tool      AITool `json:"tool"`
	Succeeded bool   `json:"succeeded"`
}

func (AITurnTool) TableName() string {
	return "ai_turn_tools"
}
