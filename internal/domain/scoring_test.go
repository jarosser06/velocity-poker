package domain

import (
	"testing"
)

func TestCalculateTaskScore(t *testing.T) {
	config := GameConfig{
		ScopeLevel:    ScopeTask,
		BlockDuration: 4,
	}
	calc := NewScoreCalculator(config)

	tests := []struct {
		name         string
		size         TShirtSize
		blocksBid    int
		blocksActual int
		wantPoints   int
		wantStatus   ScoreStatus
	}{
		{
			name:         "Medium task, hit bid exactly",
			size:         SizeM,
			blocksBid:    2,
			blocksActual: 2,
			wantPoints:   2, // (2^2 * 1) / 2 = 2
			wantStatus:   StatusHit,
		},
		{
			name:         "Medium task, beat bid",
			size:         SizeM,
			blocksBid:    2,
			blocksActual: 1,
			wantPoints:   2, // (2^2 * 1) / 2 = 2
			wantStatus:   StatusBeat,
		},
		{
			name:         "Medium task, miss by 1 block",
			size:         SizeM,
			blocksBid:    2,
			blocksActual: 3,
			wantPoints:   1, // 2 base - 1 missed = 1
			wantStatus:   StatusMiss,
		},
		{
			name:         "Medium task, miss by many blocks",
			size:         SizeM,
			blocksBid:    1,
			blocksActual: 5,
			wantPoints:   0, // 2 base - 4 missed = -2, min 0
			wantStatus:   StatusMiss,
		},
		{
			name:         "XL task, bid 1 block",
			size:         SizeXL,
			blocksBid:    1,
			blocksActual: 1,
			wantPoints:   16, // (4^2 * 1) / 1 = 16
			wantStatus:   StatusHit,
		},
		{
			name:         "Invalid size",
			size:         "INVALID",
			blocksBid:    1,
			blocksActual: 1,
			wantPoints:   0,
			wantStatus:   StatusMiss,
		},
		{
			name:         "Invalid bid (0 blocks)",
			size:         SizeM,
			blocksBid:    0,
			blocksActual: 1,
			wantPoints:   0,
			wantStatus:   StatusMiss,
		},
		{
			name:         "L task, 4 blocks (test rounding 2.25)",
			size:         SizeL,
			blocksBid:    4,
			blocksActual: 4,
			wantPoints:   2, // (3^2 * 1) / 4 = 2.25 -> rounds to 2
			wantStatus:   StatusHit,
		},
		{
			name:         "XL task, 3 blocks (test rounding 5.33)",
			size:         SizeXL,
			blocksBid:    3,
			blocksActual: 3,
			wantPoints:   5, // (4^2 * 1) / 3 = 5.33 -> rounds to 5
			wantStatus:   StatusHit,
		},
		{
			name:         "L task, 5 blocks (test rounding 1.8)",
			size:         SizeL,
			blocksBid:    5,
			blocksActual: 5,
			wantPoints:   2, // (3^2 * 1) / 5 = 1.8 -> rounds to 2
			wantStatus:   StatusHit,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calc.CalculateTaskScore(tt.size, tt.blocksBid, tt.blocksActual)
			if result.Points != tt.wantPoints {
				t.Errorf("CalculateTaskScore() points = %d, want %d", result.Points, tt.wantPoints)
			}
			if result.Status != tt.wantStatus {
				t.Errorf("CalculateTaskScore() status = %v, want %v", result.Status, tt.wantStatus)
			}
		})
	}
}

func TestCalculateTaskScoreWithDifferentScopes(t *testing.T) {
	tests := []struct {
		name       string
		scope      ScopeLevel
		multiplier int
	}{
		{"Task scope", ScopeTask, 1},
		{"Story scope", ScopeStory, 2},
		{"Epic scope", ScopeEpic, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := GameConfig{
				ScopeLevel:    tt.scope,
				BlockDuration: 4,
			}
			calc := NewScoreCalculator(config)

			result := calc.CalculateTaskScore(SizeM, 2, 2)
			expectedPoints := (2 * 2 * tt.multiplier) / 2 // (2^2 * multiplier) / 2

			if result.Points != expectedPoints {
				t.Errorf("CalculateTaskScore() with %s = %d, want %d", tt.scope, result.Points, expectedPoints)
			}
			if result.Status != StatusHit {
				t.Errorf("CalculateTaskScore() status = %v, want %v", result.Status, StatusHit)
			}
		})
	}
}

func TestCalculateTaskScoreRoundingWithScopes(t *testing.T) {
	tests := []struct {
		name         string
		scope        ScopeLevel
		size         TShirtSize
		blocksBid    int
		wantPoints   int
		description  string
	}{
		{
			name:        "M story, 3 blocks (test rounding 2.67)",
			scope:       ScopeStory,
			size:        SizeM,
			blocksBid:   3,
			wantPoints:  3, // (2^2 * 2) / 3 = 2.67 -> rounds to 3
			description: "Should round 2.67 up to 3",
		},
		{
			name:        "S epic, 2 blocks (test rounding 2.0)",
			scope:       ScopeEpic,
			size:        SizeS,
			blocksBid:   2,
			wantPoints:  2, // (1^2 * 4) / 2 = 2.0 -> exactly 2
			description: "Should be exactly 2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := GameConfig{
				ScopeLevel:    tt.scope,
				BlockDuration: 4,
			}
			calc := NewScoreCalculator(config)

			result := calc.CalculateTaskScore(tt.size, tt.blocksBid, tt.blocksBid)
			if result.Points != tt.wantPoints {
				t.Errorf("CalculateTaskScore() = %d, want %d (%s)", result.Points, tt.wantPoints, tt.description)
			}
			if result.Status != StatusHit {
				t.Errorf("CalculateTaskScore() status = %v, want %v", result.Status, StatusHit)
			}
		})
	}
}

func TestCalculateBonusScore(t *testing.T) {
	config := GameConfig{
		ScopeLevel:    ScopeTask,
		BlockDuration: 4,
	}
	calc := NewScoreCalculator(config)

	tests := []struct {
		bonusType  BonusType
		wantPoints int
	}{
		{BonusAutonomous, 25},
		{BonusHumanLoop, 10},
		{"INVALID", 0},
	}

	for _, tt := range tests {
		t.Run(string(tt.bonusType), func(t *testing.T) {
			points := calc.CalculateBonusScore(tt.bonusType)
			if points != tt.wantPoints {
				t.Errorf("CalculateBonusScore() = %d, want %d", points, tt.wantPoints)
			}
		})
	}
}

func TestCalculatePlayerStats(t *testing.T) {
	events := []RoundEvent{
		{
			Type:         EventScore,
			Player:       "test",
			BlocksBid:    intPtr(2),
			BlocksActual: intPtr(2),
			Points:       4,
			Status:       strPtr(string(StatusHit)),
		},
		{
			Type:         EventScore,
			Player:       "test",
			BlocksBid:    intPtr(1),
			BlocksActual: intPtr(3),
			Points:       1,
			Status:       strPtr(string(StatusMiss)),
		},
		{
			Type:   EventBonus,
			Player: "test",
			Points: 25,
		},
	}

	stats := CalculatePlayerStats(events)

	if stats.TotalPoints != 30 {
		t.Errorf("TotalPoints = %d, want 30", stats.TotalPoints)
	}
	if stats.TasksCompleted != 2 {
		t.Errorf("TasksCompleted = %d, want 2", stats.TasksCompleted)
	}
	if stats.HitRate != 50.0 {
		t.Errorf("HitRate = %f, want 50.0", stats.HitRate)
	}
	if stats.TotalBlocksBid != 3 {
		t.Errorf("TotalBlocksBid = %d, want 3", stats.TotalBlocksBid)
	}
	if stats.TotalBlocksUsed != 5 {
		t.Errorf("TotalBlocksUsed = %d, want 5", stats.TotalBlocksUsed)
	}
	if stats.EfficiencyRatio != 0.6 {
		t.Errorf("EfficiencyRatio = %f, want 0.6", stats.EfficiencyRatio)
	}
}

func intPtr(i int) *int {
	return &i
}

func strPtr(s string) *string {
	return &s
}