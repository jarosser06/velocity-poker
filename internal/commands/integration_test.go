package commands

import (
	"strings"
	"testing"
	"time"

	"velocity-poker/internal/domain"
	"velocity-poker/internal/storage"
)

// TestEndToEndWorkflow tests the complete game lifecycle with multiple rounds
// This integration test validates the full workflow using storage directly
func TestEndToEndWorkflow(t *testing.T) {
	tmpDir := t.TempDir()
	stor := storage.NewStorage(tmpDir)
	err := stor.EnsureDirectories()
	if err != nil {
		t.Fatalf("EnsureDirectories() error = %v", err)
	}

	// Step 1: Initialize game
	config := domain.GameConfig{
		ScopeLevel:    domain.ScopeTask,
		BlockDuration: 4,
	}
	err = stor.SaveConfig(config)
	if err != nil {
		t.Fatalf("SaveConfig() error = %v", err)
	}

	// Log game initialization (should be earliest event)
	gameInitEvent := domain.GameEvent{
		Timestamp: time.Now().Add(-10 * 24 * time.Hour),
		Type:      domain.EventGameInit,
		Data: domain.EventData{
			ScopeLevel:    &config.ScopeLevel,
			BlockDuration: &config.BlockDuration,
		},
	}
	err = stor.AppendGameEvent(gameInitEvent)
	if err != nil {
		t.Fatalf("AppendGameEvent(init) error = %v", err)
	}

	// Step 2: Create and complete multiple rounds
	roundsData := []struct {
		id       string
		startTime time.Time
		events   []domain.RoundEvent
	}{
		{
			id: "2024-01-15",
			startTime: time.Now().Add(-7 * 24 * time.Hour),
			events: []domain.RoundEvent{
				{
					Timestamp:    time.Now().Add(-7 * 24 * time.Hour + 2*time.Hour),
					Type:         domain.EventScore,
					Player:       "alice",
					BlocksBid:    intPtr(2),
					BlocksActual: intPtr(2),
					Size:         tshirtPtr(domain.SizeM),
					Points:       2,
					Status:       stringPtr("hit"),
				},
				{
					Timestamp: time.Now().Add(-7 * 24 * time.Hour + 4*time.Hour),
					Type:      domain.EventBonus,
					Player:    "bob",
					Points:    25,
					BonusType: bonusPtr(domain.BonusAutonomous),
				},
			},
		},
		{
			id: "2024-01-22",
			startTime: time.Now().Add(-4 * 24 * time.Hour),
			events: []domain.RoundEvent{
				{
					Timestamp:    time.Now().Add(-4 * 24 * time.Hour + 1*time.Hour),
					Type:         domain.EventScore,
					Player:       "alice",
					BlocksBid:    intPtr(3),
					BlocksActual: intPtr(2),
					Size:         tshirtPtr(domain.SizeL),
					Points:       9,
					Status:       stringPtr("beat"),
				},
				{
					Timestamp:    time.Now().Add(-4 * 24 * time.Hour + 3*time.Hour),
					Type:         domain.EventScore,
					Player:       "charlie",
					BlocksBid:    intPtr(1),
					BlocksActual: intPtr(3),
					Size:         tshirtPtr(domain.SizeS),
					Points:       0,
					Status:       stringPtr("miss"),
				},
			},
		},
		{
			id: "2024-01-29",
			startTime: time.Now().Add(-1 * 24 * time.Hour),
			events: []domain.RoundEvent{
				{
					Timestamp: time.Now().Add(-1 * 24 * time.Hour + 2*time.Hour),
					Type:      domain.EventBonus,
					Player:    "bob",
					Points:    10,
					BonusType: bonusPtr(domain.BonusHumanLoop),
				},
				{
					Timestamp:    time.Now().Add(-1 * 24 * time.Hour + 5*time.Hour),
					Type:         domain.EventScore,
					Player:       "alice",
					BlocksBid:    intPtr(1),
					BlocksActual: intPtr(1),
					Size:         tshirtPtr(domain.SizeXL),
					Points:       16,
					Status:       stringPtr("hit"),
				},
			},
		},
	}

	// Create and save all rounds with their game events
	for _, roundData := range roundsData {
		// Log round start
		roundStartEvent := domain.GameEvent{
			Timestamp: roundData.startTime,
			Type:      domain.EventRoundStart,
			Data: domain.EventData{
				RoundID: &roundData.id,
			},
		}
		err = stor.AppendGameEvent(roundStartEvent)
		if err != nil {
			t.Fatalf("AppendGameEvent(round start %s) error = %v", roundData.id, err)
		}

		// Create and save round
		round := domain.Round{
			ID:        roundData.id,
			Status:    "closed",
			StartedAt: roundData.startTime,
			ClosedAt:  timePtr(roundData.startTime.Add(8 * time.Hour)),
			Events:    roundData.events,
		}
		
		err = stor.SaveRound(round)
		if err != nil {
			t.Fatalf("SaveRound(%s) error = %v", roundData.id, err)
		}

		// Log round close
		roundCloseEvent := domain.GameEvent{
			Timestamp: *round.ClosedAt,
			Type:      domain.EventRoundClose,
			Data: domain.EventData{
				RoundID: &roundData.id,
			},
		}
		err = stor.AppendGameEvent(roundCloseEvent)
		if err != nil {
			t.Fatalf("AppendGameEvent(round close %s) error = %v", roundData.id, err)
		}
	}

	// Step 3: Validate LoadAllEvents works correctly across multiple rounds
	events, err := stor.LoadAllEvents()
	if err != nil {
		t.Fatalf("LoadAllEvents() error = %v", err)
	}

	// Should have: 1 game init + 3 round starts + 3 round closes + 6 scoring events = 13 total
	expectedEventCount := 13
	if len(events) != expectedEventCount {
		t.Errorf("LoadAllEvents() len = %d, want %d", len(events), expectedEventCount)
		for i, event := range events {
			t.Logf("Event %d: %s (%s) - %s", i, event.Timestamp.Format("01-02 15:04"), event.Source, event.Description)
		}
	}

	// Step 4: Validate chronological ordering
	for i := 1; i < len(events); i++ {
		if events[i-1].Timestamp.After(events[i].Timestamp) {
			t.Errorf("Events not in chronological order at index %d: %s > %s", 
				i, events[i-1].Timestamp.Format(time.RFC3339), events[i].Timestamp.Format(time.RFC3339))
		}
	}

	// Step 5: Validate round listing
	roundIDs, err := stor.ListRounds()
	if err != nil {
		t.Fatalf("ListRounds() error = %v", err)
	}

	if len(roundIDs) != 3 {
		t.Errorf("ListRounds() len = %d, want 3", len(roundIDs))
	}

	// Step 6: Validate player activity aggregation across rounds
	playerEvents := make(map[string][]domain.LogEntry)
	for _, event := range events {
		if event.Source == "rounds" {
			// Extract player name from description
			switch {
			case strings.Contains(event.Description, "@alice"):
				playerEvents["alice"] = append(playerEvents["alice"], event)
			case strings.Contains(event.Description, "@bob"):
				playerEvents["bob"] = append(playerEvents["bob"], event)
			case strings.Contains(event.Description, "@charlie"):
				playerEvents["charlie"] = append(playerEvents["charlie"], event)
			}
		}
	}

	// Validate expected player activity counts
	expectedPlayerCounts := map[string]int{
		"alice":   3, // 3 score events across all rounds
		"bob":     2, // 1 bonus + 1 bonus across rounds
		"charlie": 1, // 1 score event
	}

	for player, expectedCount := range expectedPlayerCounts {
		actualEvents := playerEvents[player]
		if len(actualEvents) != expectedCount {
			t.Errorf("Player %s events = %d, want %d", player, len(actualEvents), expectedCount)
		}
	}

	// Step 7: Validate filtering by source type
	gameEventCount := 0
	roundEventCount := 0
	for _, event := range events {
		switch event.Source {
		case "game":
			gameEventCount++
		case "rounds":
			roundEventCount++
		}
	}

	if gameEventCount != 7 { // 1 init + 3 starts + 3 closes
		t.Errorf("Game events count = %d, want 7", gameEventCount)
	}

	if roundEventCount != 6 { // 2 + 2 + 2 scoring/bonus events
		t.Errorf("Round events count = %d, want 6", roundEventCount)
	}

	// Step 8: Validate that each round can be loaded individually
	for _, roundID := range roundIDs {
		round, err := stor.LoadRound(roundID)
		if err != nil {
			t.Errorf("LoadRound(%s) error = %v", roundID, err)
			continue
		}

		if round.ID != roundID {
			t.Errorf("LoadRound(%s) returned round with ID %s", roundID, round.ID)
		}

		if round.Status != "closed" {
			t.Errorf("LoadRound(%s) status = %s, want closed", roundID, round.Status)
		}

		if len(round.Events) == 0 {
			t.Errorf("LoadRound(%s) has no events", roundID)
		}
	}

	// Step 9: Validate that log entries have correct descriptions and timestamps
	foundDescriptions := make(map[string]bool)
	for _, event := range events {
		foundDescriptions[event.Description] = true
	}

	expectedDescriptions := []string{
		"Game initialized: task scope, 4h blocks",
		"@alice scored 2 points (M task, 2/2 blocks, hit)",
		"@bob awarded 25 points (autonomous_automation)",
		"@alice scored 9 points (L task, 3/2 blocks, beat)",
		"@charlie scored 0 points (S task, 1/3 blocks, miss)",
		"@bob awarded 10 points (human_in_loop)",
		"@alice scored 16 points (XL task, 1/1 blocks, hit)",
	}

	for _, expectedDesc := range expectedDescriptions {
		if !foundDescriptions[expectedDesc] {
			t.Errorf("Expected event description not found: %s", expectedDesc)
		}
	}
}

// TestMultiRoundDataConsistency validates that data remains consistent across rounds
func TestMultiRoundDataConsistency(t *testing.T) {
	tmpDir := t.TempDir()
	stor := storage.NewStorage(tmpDir)
	err := stor.EnsureDirectories()
	if err != nil {
		t.Fatalf("EnsureDirectories() error = %v", err)
	}

	// Initialize game
	config := domain.GameConfig{
		ScopeLevel:    domain.ScopeTask,
		BlockDuration: 4,
	}
	err = stor.SaveConfig(config)
	if err != nil {
		t.Fatalf("SaveConfig() error = %v", err)
	}

	// Create and complete multiple rounds with different player activities
	rounds := []struct {
		id     string
		events []domain.RoundEvent
	}{
		{
			id: "2024-01-15",
			events: []domain.RoundEvent{
				{
					Timestamp: time.Now().Add(-2 * time.Hour),
					Type:      domain.EventScore,
					Player:    "alice",
					Points:    4,
				},
				{
					Timestamp: time.Now().Add(-1 * time.Hour),
					Type:      domain.EventBonus,
					Player:    "bob",
					Points:    25,
				},
			},
		},
		{
			id: "2024-01-22",
			events: []domain.RoundEvent{
				{
					Timestamp: time.Now().Add(-30 * time.Minute),
					Type:      domain.EventScore,
					Player:    "alice",
					Points:    8,
				},
				{
					Timestamp: time.Now().Add(-15 * time.Minute),
					Type:      domain.EventScore,
					Player:    "charlie",
					Points:    6,
				},
			},
		},
		{
			id: "2024-01-29",
			events: []domain.RoundEvent{
				{
					Timestamp: time.Now().Add(-5 * time.Minute),
					Type:      domain.EventBonus,
					Player:    "bob",
					Points:    10,
				},
			},
		},
	}

	// Save all rounds
	for _, r := range rounds {
		round := domain.Round{
			ID:        r.id,
			Status:    "closed",
			StartedAt: time.Now().Add(-3 * time.Hour),
			Events:    r.events,
		}
		
		err = stor.SaveRound(round)
		if err != nil {
			t.Fatalf("SaveRound(%s) error = %v", r.id, err)
		}
	}

	// Validate ListRounds returns all rounds
	roundIDs, err := stor.ListRounds()
	if err != nil {
		t.Fatalf("ListRounds() error = %v", err)
	}

	if len(roundIDs) != 3 {
		t.Errorf("ListRounds() len = %d, want 3", len(roundIDs))
	}

	// Validate LoadAllEvents aggregates correctly
	events, err := stor.LoadAllEvents()
	if err != nil {
		t.Fatalf("LoadAllEvents() error = %v", err)
	}

	// Should have 5 round events total (2+2+1)
	roundEventCount := 0
	for _, event := range events {
		if event.Source == "rounds" {
			roundEventCount++
		}
	}

	if roundEventCount != 5 {
		t.Errorf("Round events count = %d, want 5", roundEventCount)
	}

	// Validate chronological ordering
	for i := 1; i < len(events); i++ {
		if events[i-1].Timestamp.After(events[i].Timestamp) {
			t.Errorf("Events not in chronological order at index %d", i)
		}
	}

	// Validate player activity appears across rounds
	playerEvents := make(map[string]int)
	for _, event := range events {
		if event.Source == "rounds" {
			// Extract player name from description
			switch {
			case strings.Contains(event.Description, "@alice"):
				playerEvents["alice"]++
			case strings.Contains(event.Description, "@bob"):
				playerEvents["bob"]++
			case strings.Contains(event.Description, "@charlie"):
				playerEvents["charlie"]++
			}
		}
	}

	expectedPlayerEvents := map[string]int{
		"alice":   2, // 2 score events across rounds
		"bob":     2, // 2 bonus events across rounds  
		"charlie": 1, // 1 score event
	}

	for player, expectedCount := range expectedPlayerEvents {
		if actualCount, exists := playerEvents[player]; !exists || actualCount != expectedCount {
			t.Errorf("Player %s events = %d, want %d", player, actualCount, expectedCount)
		}
	}
}

// Helper functions for creating pointers
func intPtr(i int) *int {
	return &i
}

func stringPtr(s string) *string {
	return &s
}

func timePtr(t time.Time) *time.Time {
	return &t
}

func tshirtPtr(t domain.TShirtSize) *domain.TShirtSize {
	return &t
}

func bonusPtr(b domain.BonusType) *domain.BonusType {
	return &b
}