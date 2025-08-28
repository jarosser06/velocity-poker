package domain

import "time"

type TShirtSize string

const (
	SizeS   TShirtSize = "S"
	SizeM   TShirtSize = "M"
	SizeL   TShirtSize = "L"
	SizeXL  TShirtSize = "XL"
	SizeXXL TShirtSize = "XXL"
)

func (s TShirtSize) Points() int {
	switch s {
	case SizeS:
		return 1
	case SizeM:
		return 2
	case SizeL:
		return 3
	case SizeXL:
		return 4
	case SizeXXL:
		return 5
	default:
		return 0
	}
}

func (s TShirtSize) Valid() bool {
	return s.Points() > 0
}

type ScopeLevel string

const (
	ScopeTask  ScopeLevel = "task"
	ScopeStory ScopeLevel = "story"
	ScopeEpic  ScopeLevel = "epic"
)

func (s ScopeLevel) Multiplier() int {
	switch s {
	case ScopeTask:
		return 1
	case ScopeStory:
		return 2
	case ScopeEpic:
		return 4
	default:
		return 0
	}
}

func (s ScopeLevel) Valid() bool {
	return s.Multiplier() > 0
}

type BonusType string

const (
	BonusAutonomous BonusType = "autonomous_automation"
	BonusHumanLoop  BonusType = "human_in_loop"
)

func (b BonusType) Points() int {
	switch b {
	case BonusAutonomous:
		return 25
	case BonusHumanLoop:
		return 10
	default:
		return 0
	}
}

func (b BonusType) Valid() bool {
	return b.Points() > 0
}

type EventType string

const (
	EventGameInit     EventType = "game_init"
	EventConfigChange EventType = "config_change"
	EventRoundStart   EventType = "round_start"
	EventRoundClose   EventType = "round_close"
	EventScore        EventType = "score"
	EventBonus        EventType = "bonus"
)

type GameConfig struct {
	ScopeLevel    ScopeLevel `json:"scope_level"`
	BlockDuration int        `json:"block_duration"`
}

type GameEvent struct {
	Timestamp time.Time `json:"timestamp"`
	Type      EventType `json:"type"`
	Data      EventData `json:"data"`
}

type EventData struct {
	ScopeLevel    *ScopeLevel `json:"scope_level,omitempty"`
	BlockDuration *int        `json:"block_duration,omitempty"`
	Field         *string     `json:"field,omitempty"`
	OldValue      *string     `json:"old_value,omitempty"`
	NewValue      *string     `json:"new_value,omitempty"`
	RoundID       *string     `json:"round_id,omitempty"`
}


type Round struct {
	ID        string      `json:"round_id"`
	Status    string      `json:"status"`
	StartedAt time.Time   `json:"started_at"`
	ClosedAt  *time.Time  `json:"closed_at,omitempty"`
	Events    []RoundEvent `json:"events"`
}

type RoundEvent struct {
	Timestamp    time.Time  `json:"timestamp"`
	Type         EventType  `json:"type"`
	Player       string     `json:"player"`
	BlocksBid    *int       `json:"blocks_bid,omitempty"`
	BlocksActual *int       `json:"blocks_actual,omitempty"`
	Size         *TShirtSize `json:"size,omitempty"`
	Points       int        `json:"points"`
	Status       *string    `json:"status,omitempty"`
	BonusType    *BonusType `json:"bonus_type,omitempty"`
	Description  *string    `json:"description,omitempty"`
}

type ScoreStatus string

const (
	StatusHit  ScoreStatus = "hit"
	StatusBeat ScoreStatus = "beat"
	StatusMiss ScoreStatus = "miss"
)

type LogEntry struct {
	Timestamp   time.Time `json:"timestamp"`
	Source      string    `json:"source"`      // "game" or "rounds"
	Description string    `json:"description"`
}