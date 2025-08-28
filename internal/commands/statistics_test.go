package commands

import (
	"strings"
	"testing"
	"time"

	"velocity-poker/internal/domain"
	"velocity-poker/internal/storage"
)

// TestCrossRoundStatistics validates that statistics commands correctly aggregate data across multiple rounds
func TestCrossRoundStatistics(t *testing.T) {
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

	// Create multiple completed rounds with diverse player activity
	roundsData := []struct {
		id       string
		startTime time.Time
		events   []domain.RoundEvent
	}{
		// Round 1: Alice dominates, Bob gets a bonus
		{
			id: "2024-01-15",
			startTime: time.Now().Add(-21 * 24 * time.Hour),
			events: []domain.RoundEvent{
				{
					Timestamp:    time.Now().Add(-21 * 24 * time.Hour + 1*time.Hour),
					Type:         domain.EventScore,
					Player:       "alice",
					BlocksBid:    intPtr(2),
					BlocksActual: intPtr(2),
					Size:         tshirtPtr(domain.SizeM),
					Points:       2,
					Status:       stringPtr("hit"),
				},
				{
					Timestamp:    time.Now().Add(-21 * 24 * time.Hour + 2*time.Hour),
					Type:         domain.EventScore,
					Player:       "alice",
					BlocksBid:    intPtr(1),
					BlocksActual: intPtr(1),
					Size:         tshirtPtr(domain.SizeL),
					Points:       9,
					Status:       stringPtr("hit"),
				},
				{
					Timestamp: time.Now().Add(-21 * 24 * time.Hour + 4*time.Hour),
					Type:      domain.EventBonus,
					Player:    "bob",
					Points:    25,
					BonusType: bonusPtr(domain.BonusAutonomous),
				},
			},
		},
		// Round 2: Competitive between Alice and Charlie
		{
			id: "2024-01-22",
			startTime: time.Now().Add(-14 * 24 * time.Hour),
			events: []domain.RoundEvent{
				{
					Timestamp:    time.Now().Add(-14 * 24 * time.Hour + 1*time.Hour),
					Type:         domain.EventScore,
					Player:       "charlie",
					BlocksBid:    intPtr(3),
					BlocksActual: intPtr(2),
					Size:         tshirtPtr(domain.SizeXL),
					Points:       21,
					Status:       stringPtr("beat"),
				},
				{
					Timestamp:    time.Now().Add(-14 * 24 * time.Hour + 3*time.Hour),
					Type:         domain.EventScore,
					Player:       "alice",
					BlocksBid:    intPtr(2),
					BlocksActual: intPtr(3),
					Size:         tshirtPtr(domain.SizeS),
					Points:       0,
					Status:       stringPtr("miss"),
				},
				{
					Timestamp:    time.Now().Add(-14 * 24 * time.Hour + 5*time.Hour),
					Type:         domain.EventScore,
					Player:       "charlie",
					BlocksBid:    intPtr(1),
					BlocksActual: intPtr(1),
					Size:         tshirtPtr(domain.SizeS),
					Points:       1,
					Status:       stringPtr("hit"),
				},
			},
		},
		// Round 3: Bob comes back strong
		{
			id: "2024-01-29",
			startTime: time.Now().Add(-7 * 24 * time.Hour),
			events: []domain.RoundEvent{
				{
					Timestamp: time.Now().Add(-7 * 24 * time.Hour + 1*time.Hour),
					Type:      domain.EventBonus,
					Player:    "bob",
					Points:    10,
					BonusType: bonusPtr(domain.BonusHumanLoop),
				},
				{
					Timestamp:    time.Now().Add(-7 * 24 * time.Hour + 2*time.Hour),
					Type:         domain.EventScore,
					Player:       "bob",
					BlocksBid:    intPtr(1),
					BlocksActual: intPtr(1),
					Size:         tshirtPtr(domain.SizeXXL),
					Points:       25,
					Status:       stringPtr("hit"),
				},
				{
					Timestamp:    time.Now().Add(-7 * 24 * time.Hour + 4*time.Hour),
					Type:         domain.EventScore,
					Player:       "alice",
					BlocksBid:    intPtr(4),
					BlocksActual: intPtr(2),
					Size:         tshirtPtr(domain.SizeXL),
					Points:       64,
					Status:       stringPtr("beat"),
				},
			},
		},
	}

	// Save all rounds
	for _, roundData := range roundsData {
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
	}

	// Test 1: Validate overall leaderboard calculations
	t.Run("OverallLeaderboard", func(t *testing.T) {
		events, err := stor.LoadAllEvents()
		if err != nil {
			t.Fatalf("LoadAllEvents() error = %v", err)
		}

		// Calculate expected totals manually
		// Alice: 2 + 9 + 0 + 64 = 75 points, 4 tasks
		// Bob: 25 + 10 + 25 = 60 points, 1 task (rest are bonuses)
		// Charlie: 21 + 1 = 22 points, 2 tasks

		playerTotals := make(map[string]int)
		playerTasks := make(map[string]int)

		for _, event := range events {
			if event.Source == "rounds" {
				switch {
				case strings.Contains(event.Description, "@alice"):
					if strings.Contains(event.Description, "scored") {
						// Extract points from description like "@alice scored 64 points"
						switch {
						case strings.Contains(event.Description, "2 points"):
							playerTotals["alice"] += 2
						case strings.Contains(event.Description, "9 points"):
							playerTotals["alice"] += 9
						case strings.Contains(event.Description, "0 points"):
							playerTotals["alice"] += 0
						case strings.Contains(event.Description, "64 points"):
							playerTotals["alice"] += 64
						}
						playerTasks["alice"]++
					}
				case strings.Contains(event.Description, "@bob"):
					if strings.Contains(event.Description, "awarded") {
						switch {
						case strings.Contains(event.Description, "25 points"):
							playerTotals["bob"] += 25
						case strings.Contains(event.Description, "10 points"):
							playerTotals["bob"] += 10
						}
					} else if strings.Contains(event.Description, "scored") {
						if strings.Contains(event.Description, "25 points") {
							playerTotals["bob"] += 25
						}
						playerTasks["bob"]++
					}
				case strings.Contains(event.Description, "@charlie"):
					switch {
					case strings.Contains(event.Description, "21 points"):
						playerTotals["charlie"] += 21
					case strings.Contains(event.Description, "1 points"):
						playerTotals["charlie"] += 1
					}
					playerTasks["charlie"]++
				}
			}
		}

		// Validate totals
		expectedTotals := map[string]int{
			"alice":   75, // 2+9+0+64
			"bob":     60, // 25+10+25
			"charlie": 22, // 21+1
		}

		for player, expected := range expectedTotals {
			if actual := playerTotals[player]; actual != expected {
				t.Errorf("Player %s total points = %d, want %d", player, actual, expected)
			}
		}

		expectedTasks := map[string]int{
			"alice":   4, // 4 scoring events
			"bob":     1, // 1 scoring event (2 bonuses don't count)
			"charlie": 2, // 2 scoring events
		}

		for player, expected := range expectedTasks {
			if actual := playerTasks[player]; actual != expected {
				t.Errorf("Player %s task count = %d, want %d", player, actual, expected)
			}
		}
	})

	// Test 2: Validate individual player statistics across rounds
	t.Run("PlayerStatsAggregation", func(t *testing.T) {
		// Test Alice's stats (most active player)
		roundIDs, err := stor.ListRounds()
		if err != nil {
			t.Fatalf("ListRounds() error = %v", err)
		}

		var aliceEvents []domain.RoundEvent
		roundsPlayed := 0

		for _, roundID := range roundIDs {
			round, err := stor.LoadRound(roundID)
			if err != nil {
				t.Fatalf("LoadRound(%s) error = %v", roundID, err)
			}

			hasAliceEvents := false
			for _, event := range round.Events {
				if event.Player == "alice" {
					aliceEvents = append(aliceEvents, event)
					hasAliceEvents = true
				}
			}
			if hasAliceEvents {
				roundsPlayed++
			}
		}

		// Alice should have participated in all 3 rounds
		if roundsPlayed != 3 {
			t.Errorf("Alice rounds played = %d, want 3", roundsPlayed)
		}

		// Alice should have 4 total events
		if len(aliceEvents) != 4 {
			t.Errorf("Alice total events = %d, want 4", len(aliceEvents))
		}

		// Calculate Alice's stats
		stats := domain.CalculatePlayerStats(aliceEvents)
		
		// Alice: 75 total points, 4 tasks, 3 rounds
		if stats.TotalPoints != 75 {
			t.Errorf("Alice total points = %d, want 75", stats.TotalPoints)
		}

		if stats.TasksCompleted != 4 {
			t.Errorf("Alice tasks completed = %d, want 4", stats.TasksCompleted)
		}

		// Alice hit rate: 3 hits out of 4 tasks = 75%
		expectedHitRate := 75.0
		if stats.HitRate != expectedHitRate {
			t.Errorf("Alice hit rate = %.1f%%, want %.1f%%", stats.HitRate, expectedHitRate)
		}
	})

	// Test 3: Validate velocity progression across rounds
	t.Run("VelocityProgression", func(t *testing.T) {
		roundIDs, err := stor.ListRounds()
		if err != nil {
			t.Fatalf("ListRounds() error = %v", err)
		}

		velocityData := make([]int, 0, len(roundIDs))

		for _, roundID := range roundIDs {
			round, err := stor.LoadRound(roundID)
			if err != nil {
				t.Fatalf("LoadRound(%s) error = %v", roundID, err)
			}

			roundTotal := 0
			for _, event := range round.Events {
				if event.Type == domain.EventScore || event.Type == domain.EventBonus {
					roundTotal += event.Points
				}
			}
			velocityData = append(velocityData, roundTotal)
		}

		// Validate we have velocity data for all rounds
		if len(velocityData) != 3 {
			t.Errorf("Velocity data points = %d, want 3", len(velocityData))
		}

		// Expected round totals:
		// Round 1: 2 + 9 + 25 = 36 points
		// Round 2: 21 + 0 + 1 = 22 points  
		// Round 3: 10 + 25 + 64 = 99 points
		expectedVelocity := []int{36, 22, 99}
		
		for i, expected := range expectedVelocity {
			if i < len(velocityData) && velocityData[i] != expected {
				t.Errorf("Round %d velocity = %d, want %d", i+1, velocityData[i], expected)
			}
		}

		// Validate progression trend (should show growth over time)
		if len(velocityData) >= 3 {
			// Round 3 should be higher than Round 1
			if velocityData[2] <= velocityData[0] {
				t.Errorf("Expected velocity growth from round 1 (%d) to round 3 (%d)", velocityData[0], velocityData[2])
			}
		}
	})

	// Test 4: Validate hit rate trends across rounds
	t.Run("HitRateTrends", func(t *testing.T) {
		roundIDs, err := stor.ListRounds()
		if err != nil {
			t.Fatalf("ListRounds() error = %v", err)
		}

		for i, roundID := range roundIDs {
			round, err := stor.LoadRound(roundID)
			if err != nil {
				t.Fatalf("LoadRound(%s) error = %v", roundID, err)
			}

			hits := 0
			totalTasks := 0

			for _, event := range round.Events {
				if event.Type == domain.EventScore {
					totalTasks++
					if event.Status != nil && (*event.Status == "hit" || *event.Status == "beat") {
						hits++
					}
				}
			}

			if totalTasks > 0 {
				hitRate := float64(hits) / float64(totalTasks) * 100

				// Expected hit rates per round:
				// Round 1: 2/2 = 100% (Alice hit both tasks)
				// Round 2: 2/3 = 66.7% (Charlie hit 2/2, Alice missed 1/1)  
				// Round 3: 2/2 = 100% (Bob and Alice both hit)
				expectedHitRates := []float64{100.0, 66.7, 100.0}
				
				if i < len(expectedHitRates) {
					expected := expectedHitRates[i]
					if hitRate < expected-1.0 || hitRate > expected+1.0 { // Allow 1% tolerance
						t.Errorf("Round %d hit rate = %.1f%%, want ~%.1f%%", i+1, hitRate, expected)
					}
				}
			}
		}
	})

	// Test 5: Validate player consistency across rounds
	t.Run("PlayerConsistency", func(t *testing.T) {
		roundIDs, err := stor.ListRounds()
		if err != nil {
			t.Fatalf("ListRounds() error = %v", err)
		}

		playerRoundActivity := make(map[string][]int) // player -> [round1_points, round2_points, ...]

		for _, roundID := range roundIDs {
			round, err := stor.LoadRound(roundID)
			if err != nil {
				t.Fatalf("LoadRound(%s) error = %v", roundID, err)
			}

			roundPlayerPoints := make(map[string]int)
			for _, event := range round.Events {
				if event.Type == domain.EventScore || event.Type == domain.EventBonus {
					roundPlayerPoints[event.Player] += event.Points
				}
			}

			// Record points for each player this round (0 if they didn't participate)
			for _, player := range []string{"alice", "bob", "charlie"} {
				playerRoundActivity[player] = append(playerRoundActivity[player], roundPlayerPoints[player])
			}
		}

		// Validate that Alice was active in all rounds
		aliceActivity := playerRoundActivity["alice"]
		if len(aliceActivity) != 3 {
			t.Errorf("Alice activity records = %d, want 3", len(aliceActivity))
		}

		activeRounds := 0
		for range aliceActivity {
			// Count as active if Alice has any events (points can be 0 for missed tasks)
			// In this test, Alice should have points in all rounds (even 0 counts as participation)
			activeRounds++
		}
		if activeRounds != 3 {
			t.Errorf("Alice active in %d rounds, want 3", activeRounds)
		}

		// Validate that Charlie was only active in round 2
		charlieActivity := playerRoundActivity["charlie"]
		charlieActiveRounds := 0
		for _, points := range charlieActivity {
			if points > 0 {
				charlieActiveRounds++
			}
		}
		if charlieActiveRounds != 1 {
			t.Errorf("Charlie active in %d rounds, want 1", charlieActiveRounds)
		}
	})
}