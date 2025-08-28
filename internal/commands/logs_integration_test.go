package commands

import (
	"strings"
	"testing"
	"time"

	"velocity-poker/internal/domain"
	"velocity-poker/internal/storage"
)

// TestLogsCommandIntegration tests the logs command across multiple rounds with various filtering options
func TestLogsCommandIntegration(t *testing.T) {
	tmpDir := t.TempDir()
	stor := storage.NewStorage(tmpDir)
	err := stor.EnsureDirectories()
	if err != nil {
		t.Fatalf("EnsureDirectories() error = %v", err)
	}

	// Set up game configuration
	config := domain.GameConfig{
		ScopeLevel:    domain.ScopeTask,
		BlockDuration: 4,
	}
	err = stor.SaveConfig(config)
	if err != nil {
		t.Fatalf("SaveConfig() error = %v", err)
	}

	// Log game initialization
	gameInitEvent := domain.GameEvent{
		Timestamp: time.Now().Add(-30 * 24 * time.Hour),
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

	// Create multiple completed rounds with diverse activity patterns
	roundsData := []struct {
		id        string
		startTime time.Time
		events    []domain.RoundEvent
	}{
		// Round 1: Mixed scoring and bonus activity
		{
			id:        "2024-01-15",
			startTime: time.Now().Add(-21 * 24 * time.Hour),
			events: []domain.RoundEvent{
				{
					Timestamp:    time.Now().Add(-21*24*time.Hour + 1*time.Hour),
					Type:         domain.EventScore,
					Player:       "alice",
					BlocksBid:    intPtr(2),
					BlocksActual: intPtr(2),
					Size:         tshirtPtr(domain.SizeM),
					Points:       2,
					Status:       stringPtr("hit"),
				},
				{
					Timestamp:    time.Now().Add(-21*24*time.Hour + 2*time.Hour),
					Type:         domain.EventScore,
					Player:       "bob",
					BlocksBid:    intPtr(1),
					BlocksActual: intPtr(3),
					Size:         tshirtPtr(domain.SizeS),
					Points:       0,
					Status:       stringPtr("miss"),
				},
				{
					Timestamp: time.Now().Add(-21*24*time.Hour + 3*time.Hour),
					Type:      domain.EventBonus,
					Player:    "alice",
					Points:    25,
					BonusType: bonusPtr(domain.BonusAutonomous),
				},
			},
		},
		// Round 2: High scoring round
		{
			id:        "2024-01-22",
			startTime: time.Now().Add(-14 * 24 * time.Hour),
			events: []domain.RoundEvent{
				{
					Timestamp:    time.Now().Add(-14*24*time.Hour + 1*time.Hour),
					Type:         domain.EventScore,
					Player:       "charlie",
					BlocksBid:    intPtr(3),
					BlocksActual: intPtr(2),
					Size:         tshirtPtr(domain.SizeXL),
					Points:       16,
					Status:       stringPtr("beat"),
				},
				{
					Timestamp:    time.Now().Add(-14*24*time.Hour + 2*time.Hour),
					Type:         domain.EventScore,
					Player:       "alice",
					BlocksBid:    intPtr(1),
					BlocksActual: intPtr(1),
					Size:         tshirtPtr(domain.SizeXXL),
					Points:       25,
					Status:       stringPtr("hit"),
				},
				{
					Timestamp: time.Now().Add(-14*24*time.Hour + 4*time.Hour),
					Type:      domain.EventBonus,
					Player:    "bob",
					Points:    10,
					BonusType: bonusPtr(domain.BonusHumanLoop),
				},
			},
		},
		// Round 3: Recent activity
		{
			id:        "2024-01-29",
			startTime: time.Now().Add(-7 * 24 * time.Hour),
			events: []domain.RoundEvent{
				{
					Timestamp:    time.Now().Add(-7*24*time.Hour + 1*time.Hour),
					Type:         domain.EventScore,
					Player:       "dave",
					BlocksBid:    intPtr(2),
					BlocksActual: intPtr(1),
					Size:         tshirtPtr(domain.SizeL),
					Points:       9,
					Status:       stringPtr("beat"),
				},
				{
					Timestamp: time.Now().Add(-7*24*time.Hour + 3*time.Hour),
					Type:      domain.EventBonus,
					Player:    "charlie",
					Points:    25,
					BonusType: bonusPtr(domain.BonusAutonomous),
				},
			},
		},
	}

	// Save all rounds with their game events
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

	// Test 1: All logs (no filtering)
	t.Run("AllLogs", func(t *testing.T) {
		logs, err := loadAllLogs(stor, "", 0, 0)
		if err != nil {
			t.Fatalf("loadAllLogs() error = %v", err)
		}

		// Should have: 1 init + 3 starts + 3 closes + 8 scoring/bonus events = 15 total
		expectedCount := 15
		if len(logs) != expectedCount {
			t.Errorf("Total logs count = %d, want %d", len(logs), expectedCount)
		}

		// Validate chronological ordering
		for i := 1; i < len(logs); i++ {
			if logs[i-1].Timestamp.After(logs[i].Timestamp) {
				t.Errorf("Logs not in chronological order at index %d", i)
			}
		}

		// Validate we have both game and round events
		gameEvents := 0
		roundEvents := 0
		for _, log := range logs {
			switch log.Source {
			case "game":
				gameEvents++
			case "rounds":
				roundEvents++
			}
		}

		if gameEvents != 7 { // 1 init + 3 starts + 3 closes
			t.Errorf("Game events count = %d, want 7", gameEvents)
		}

		if roundEvents != 8 { // 3 + 3 + 2 scoring/bonus events
			t.Errorf("Round events count = %d, want 8", roundEvents)
		}
	})

	// Test 2: Filter by source type - game events only
	t.Run("GameEventsOnly", func(t *testing.T) {
		logs, err := loadAllLogs(stor, "game", 0, 0)
		if err != nil {
			t.Fatalf("loadAllLogs(game) error = %v", err)
		}

		if len(logs) != 7 {
			t.Errorf("Game logs count = %d, want 7", len(logs))
		}

		// All should be game events
		for _, log := range logs {
			if log.Source != "game" {
				t.Errorf("Expected game event, got %s: %s", log.Source, log.Description)
			}
		}

		// Validate we have expected game event types
		expectedDescriptions := []string{
			"Game initialized: task scope, 4h blocks",
		}

		found := make(map[string]bool)
		for _, log := range logs {
			found[log.Description] = true
		}

		for _, expected := range expectedDescriptions {
			if !found[expected] {
				t.Errorf("Expected game event not found: %s", expected)
			}
		}
	})

	// Test 3: Filter by source type - round events only
	t.Run("RoundEventsOnly", func(t *testing.T) {
		logs, err := loadAllLogs(stor, "rounds", 0, 0)
		if err != nil {
			t.Fatalf("loadAllLogs(rounds) error = %v", err)
		}

		if len(logs) != 8 {
			t.Errorf("Round logs count = %d, want 8", len(logs))
		}

		// All should be round events
		for _, log := range logs {
			if log.Source != "rounds" {
				t.Errorf("Expected round event, got %s: %s", log.Source, log.Description)
			}
		}

		// Validate player activity appears
		playerMentions := make(map[string]int)
		for _, log := range logs {
			desc := log.Description
			if strings.Contains(desc, "@alice") {
				playerMentions["alice"]++
			}
			if strings.Contains(desc, "@bob") {
				playerMentions["bob"]++
			}
			if strings.Contains(desc, "@charlie") {
				playerMentions["charlie"]++
			}
			if strings.Contains(desc, "@dave") {
				playerMentions["dave"]++
			}
		}

		expectedMentions := map[string]int{
			"alice":   3, // 2 scores + 1 bonus
			"bob":     2, // 1 score + 1 bonus
			"charlie": 2, // 1 score + 1 bonus
			"dave":    1, // 1 score
		}

		for player, expected := range expectedMentions {
			if actual, exists := playerMentions[player]; !exists || actual != expected {
				t.Errorf("Player %s mentions = %d, want %d", player, actual, expected)
			}
		}
	})

	// Test 4: Head filtering (most recent N events)
	t.Run("HeadFiltering", func(t *testing.T) {
		logs, err := loadAllLogs(stor, "", 5, 0)
		if err != nil {
			t.Fatalf("loadAllLogs(head=5) error = %v", err)
		}

		if len(logs) != 5 {
			t.Errorf("Head filtered logs count = %d, want 5", len(logs))
		}

		// Should be the 5 most recent events
		// Validate they are still in chronological order
		for i := 1; i < len(logs); i++ {
			if logs[i-1].Timestamp.After(logs[i].Timestamp) {
				t.Errorf("Head filtered logs not in chronological order at index %d", i)
			}
		}

		// Most recent should be from the latest round
		foundRecentRound := false
		for _, log := range logs {
			if strings.Contains(log.Description, "2024-01-29") || strings.Contains(log.Description, "@dave") || strings.Contains(log.Description, "@charlie") {
				foundRecentRound = true
			}
		}
		if !foundRecentRound {
			t.Error("Head filtered logs should include recent round events")
		}
	})

	// Test 5: Tail filtering (oldest N events)
	t.Run("TailFiltering", func(t *testing.T) {
		logs, err := loadAllLogs(stor, "", 0, 5)
		if err != nil {
			t.Fatalf("loadAllLogs(tail=5) error = %v", err)
		}

		if len(logs) != 5 {
			t.Errorf("Tail filtered logs count = %d, want 5", len(logs))
		}

		// Should be the 5 oldest events
		// First should be game initialization
		if !strings.Contains(logs[0].Description, "Game initialized") {
			t.Errorf("Tail filtered logs should start with game initialization, got: %s", logs[0].Description)
		}

		// Should include earliest round events
		foundEarlyRound := false
		for _, log := range logs {
			if strings.Contains(log.Description, "2024-01-15") {
				foundEarlyRound = true
			}
		}
		if !foundEarlyRound {
			t.Error("Tail filtered logs should include early round events")
		}
	})

	// Test 6: Combined filtering (rounds + head)
	t.Run("CombinedFiltering", func(t *testing.T) {
		logs, err := loadAllLogs(stor, "rounds", 3, 0)
		if err != nil {
			t.Fatalf("loadAllLogs(rounds, head=3) error = %v", err)
		}

		if len(logs) != 3 {
			t.Errorf("Combined filtered logs count = %d, want 3", len(logs))
		}

		// All should be round events
		for _, log := range logs {
			if log.Source != "rounds" {
				t.Errorf("Expected round event, got %s: %s", log.Source, log.Description)
			}
		}

		// Should be most recent round events (from round 3)
		foundRound3Events := 0
		for _, log := range logs {
			if strings.Contains(log.Description, "@dave") || strings.Contains(log.Description, "@charlie") {
				foundRound3Events++
			}
		}
		if foundRound3Events != 2 {
			t.Errorf("Expected 2 events from round 3, got %d", foundRound3Events)
		}
	})

	// Test 7: Edge cases
	t.Run("EdgeCases", func(t *testing.T) {
		// Test with head larger than total events
		logs, err := loadAllLogs(stor, "", 100, 0)
		if err != nil {
			t.Fatalf("loadAllLogs(head=100) error = %v", err)
		}
		if len(logs) != 15 { // Should return all available events
			t.Errorf("Head=100 logs count = %d, want 15", len(logs))
		}

		// Test with tail larger than total events
		logs, err = loadAllLogs(stor, "", 0, 100)
		if err != nil {
			t.Fatalf("loadAllLogs(tail=100) error = %v", err)
		}
		if len(logs) != 15 { // Should return all available events
			t.Errorf("Tail=100 logs count = %d, want 15", len(logs))
		}

		// Test with invalid source type (should return no events)
		logs, err = loadAllLogs(stor, "invalid", 0, 0)
		if err != nil {
			t.Fatalf("loadAllLogs(invalid) error = %v", err)
		}
		if len(logs) != 0 {
			t.Errorf("Invalid source logs count = %d, want 0", len(logs))
		}
	})

	// Test 8: Validate log content accuracy across rounds
	t.Run("LogContentAccuracy", func(t *testing.T) {
		logs, err := loadAllLogs(stor, "rounds", 0, 0)
		if err != nil {
			t.Fatalf("loadAllLogs(rounds) error = %v", err)
		}

		// Find specific expected log entries
		expectedLogs := []string{
			"@alice scored 2 points (M task, 2/2 blocks, hit)",
			"@bob scored 0 points (S task, 1/3 blocks, miss)",
			"@alice awarded 25 points (autonomous_automation)",
			"@charlie scored 16 points (XL task, 3/2 blocks, beat)",
			"@alice scored 25 points (XXL task, 1/1 blocks, hit)",
			"@bob awarded 10 points (human_in_loop)",
			"@dave scored 9 points (L task, 2/1 blocks, beat)",
			"@charlie awarded 25 points (autonomous_automation)",
		}

		foundLogs := make(map[string]bool)
		for _, log := range logs {
			foundLogs[log.Description] = true
		}

		for _, expected := range expectedLogs {
			if !foundLogs[expected] {
				t.Errorf("Expected log entry not found: %s", expected)
			}
		}

		// Verify no duplicate log entries
		logCounts := make(map[string]int)
		for _, log := range logs {
			logCounts[log.Description]++
		}

		for desc, count := range logCounts {
			if count > 1 {
				t.Errorf("Duplicate log entry found: %s (count: %d)", desc, count)
			}
		}
	})
}

// loadAllLogs simulates what the logs command does internally
func loadAllLogs(stor *storage.Storage, sourceFilter string, head, tail int) ([]domain.LogEntry, error) {
	allEvents, err := stor.LoadAllEvents()
	if err != nil {
		return nil, err
	}

	// Apply source filtering
	var filteredEvents []domain.LogEntry
	if sourceFilter != "" {
		for _, event := range allEvents {
			if event.Source == sourceFilter {
				filteredEvents = append(filteredEvents, event)
			}
		}
	} else {
		filteredEvents = allEvents
	}

	// Apply head/tail filtering
	if head > 0 && head < len(filteredEvents) {
		// Take the most recent N events (end of slice since it's chronological)
		start := len(filteredEvents) - head
		filteredEvents = filteredEvents[start:]
	}
	
	if tail > 0 && tail < len(filteredEvents) {
		// Take the oldest N events (beginning of slice)
		filteredEvents = filteredEvents[:tail]
	}

	return filteredEvents, nil
}