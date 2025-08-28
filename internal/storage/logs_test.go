package storage

import (
	"strings"
	"testing"
	"time"

	"velocity-poker/internal/domain"
)

func TestLoadAllEventsEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	storage := NewStorage(tmpDir)
	err := storage.EnsureDirectories()
	if err != nil {
		t.Fatalf("EnsureDirectories() error = %v", err)
	}

	events, err := storage.LoadAllEvents()
	if err != nil {
		t.Fatalf("LoadAllEvents() error = %v", err)
	}

	if len(events) != 0 {
		t.Errorf("LoadAllEvents() len = %d, want 0", len(events))
	}
}

func TestLoadAllEventsGameOnly(t *testing.T) {
	tmpDir := t.TempDir()
	storage := NewStorage(tmpDir)
	err := storage.EnsureDirectories()
	if err != nil {
		t.Fatalf("EnsureDirectories() error = %v", err)
	}

	// Add game events
	scopeLevel := domain.ScopeTask
	blockDuration := 4
	event1 := domain.GameEvent{
		Timestamp: time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC),
		Type:      domain.EventGameInit,
		Data: domain.EventData{
			ScopeLevel:    &scopeLevel,
			BlockDuration: &blockDuration,
		},
	}

	roundID := "2024-01-15"
	event2 := domain.GameEvent{
		Timestamp: time.Date(2024, 1, 15, 9, 5, 0, 0, time.UTC),
		Type:      domain.EventRoundStart,
		Data: domain.EventData{
			RoundID: &roundID,
		},
	}

	err = storage.AppendGameEvent(event1)
	if err != nil {
		t.Fatalf("AppendGameEvent() error = %v", err)
	}

	err = storage.AppendGameEvent(event2)
	if err != nil {
		t.Fatalf("AppendGameEvent() error = %v", err)
	}

	events, err := storage.LoadAllEvents()
	if err != nil {
		t.Fatalf("LoadAllEvents() error = %v", err)
	}

	if len(events) != 2 {
		t.Errorf("LoadAllEvents() len = %d, want 2", len(events))
	}

	// Check first event
	if events[0].Source != "game" {
		t.Errorf("events[0].Source = %s, want game", events[0].Source)
	}

	if events[0].Description != "Game initialized: task scope, 4h blocks" {
		t.Errorf("events[0].Description = %s, want 'Game initialized: task scope, 4h blocks'", events[0].Description)
	}

	// Check second event
	if events[1].Source != "game" {
		t.Errorf("events[1].Source = %s, want game", events[1].Source)
	}

	if events[1].Description != "Round 2024-01-15 started" {
		t.Errorf("events[1].Description = %s, want 'Round 2024-01-15 started'", events[1].Description)
	}

	// Check chronological order
	if events[0].Timestamp.After(events[1].Timestamp) {
		t.Errorf("Events not in chronological order")
	}
}

func TestLoadAllEventsRoundsOnly(t *testing.T) {
	tmpDir := t.TempDir()
	storage := NewStorage(tmpDir)
	err := storage.EnsureDirectories()
	if err != nil {
		t.Fatalf("EnsureDirectories() error = %v", err)
	}

	// Create round with events
	round := domain.Round{
		ID:        "2024-01-15",
		Status:    "closed",
		StartedAt: time.Now(),
		Events: []domain.RoundEvent{
			{
				Timestamp:    time.Date(2024, 1, 15, 14, 30, 0, 0, time.UTC),
				Type:         domain.EventScore,
				Player:       "alice",
				BlocksBid:    &[]int{2}[0],
				BlocksActual: &[]int{2}[0],
				Size:         tshirtPtr(domain.SizeM),
				Points:       4,
				Status:       &[]string{string(domain.StatusHit)}[0],
			},
			{
				Timestamp: time.Date(2024, 1, 15, 15, 45, 0, 0, time.UTC),
				Type:      domain.EventBonus,
				Player:    "bob",
				Points:    25,
				BonusType: bonusPtr(domain.BonusAutonomous),
			},
		},
	}

	err = storage.SaveRound(round)
	if err != nil {
		t.Fatalf("SaveRound() error = %v", err)
	}

	events, err := storage.LoadAllEvents()
	if err != nil {
		t.Fatalf("LoadAllEvents() error = %v", err)
	}

	if len(events) != 2 {
		t.Errorf("LoadAllEvents() len = %d, want 2", len(events))
	}

	// Check first event (score)
	if events[0].Source != "rounds" {
		t.Errorf("events[0].Source = %s, want rounds", events[0].Source)
	}

	expectedDesc := "@alice scored 4 points (M task, 2/2 blocks, hit)"
	if events[0].Description != expectedDesc {
		t.Errorf("events[0].Description = %s, want %s", events[0].Description, expectedDesc)
	}

	// Check second event (bonus)
	if events[1].Source != "rounds" {
		t.Errorf("events[1].Source = %s, want rounds", events[1].Source)
	}

	expectedDesc2 := "@bob awarded 25 points (autonomous_automation)"
	if events[1].Description != expectedDesc2 {
		t.Errorf("events[1].Description = %s, want %s", events[1].Description, expectedDesc2)
	}
}

func TestLoadAllEventsMixed(t *testing.T) {
	tmpDir := t.TempDir()
	storage := NewStorage(tmpDir)
	err := storage.EnsureDirectories()
	if err != nil {
		t.Fatalf("EnsureDirectories() error = %v", err)
	}

	// Add game event
	scopeLevel := domain.ScopeTask
	blockDuration := 4
	gameEvent := domain.GameEvent{
		Timestamp: time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC),
		Type:      domain.EventGameInit,
		Data: domain.EventData{
			ScopeLevel:    &scopeLevel,
			BlockDuration: &blockDuration,
		},
	}

	err = storage.AppendGameEvent(gameEvent)
	if err != nil {
		t.Fatalf("AppendGameEvent() error = %v", err)
	}

	// Add round with event that comes after game event
	round := domain.Round{
		ID:        "2024-01-15",
		Status:    "closed",
		StartedAt: time.Now(),
		Events: []domain.RoundEvent{
			{
				Timestamp: time.Date(2024, 1, 15, 14, 30, 0, 0, time.UTC),
				Type:      domain.EventScore,
				Player:    "alice",
				Points:    4,
			},
		},
	}

	err = storage.SaveRound(round)
	if err != nil {
		t.Fatalf("SaveRound() error = %v", err)
	}

	events, err := storage.LoadAllEvents()
	if err != nil {
		t.Fatalf("LoadAllEvents() error = %v", err)
	}

	if len(events) != 2 {
		t.Errorf("LoadAllEvents() len = %d, want 2", len(events))
	}

	// Should be sorted chronologically: game event first, then round event
	if events[0].Source != "game" {
		t.Errorf("events[0].Source = %s, want game (should be first chronologically)", events[0].Source)
	}

	if events[1].Source != "rounds" {
		t.Errorf("events[1].Source = %s, want rounds (should be second chronologically)", events[1].Source)
	}
}

func TestSortLogEntries(t *testing.T) {
	storage := NewStorage("")

	entries := []domain.LogEntry{
		{
			Timestamp:   time.Date(2024, 1, 15, 15, 0, 0, 0, time.UTC),
			Source:      "rounds",
			Description: "Later event",
		},
		{
			Timestamp:   time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC),
			Source:      "game",
			Description: "Earlier event",
		},
		{
			Timestamp:   time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC),
			Source:      "rounds",
			Description: "Middle event",
		},
	}

	sorted := storage.sortLogEntries(entries)

	if len(sorted) != 3 {
		t.Errorf("sortLogEntries() len = %d, want 3", len(sorted))
	}

	// Should be in chronological order
	if sorted[0].Description != "Earlier event" {
		t.Errorf("sorted[0].Description = %s, want 'Earlier event'", sorted[0].Description)
	}

	if sorted[1].Description != "Middle event" {
		t.Errorf("sorted[1].Description = %s, want 'Middle event'", sorted[1].Description)
	}

	if sorted[2].Description != "Later event" {
		t.Errorf("sorted[2].Description = %s, want 'Later event'", sorted[2].Description)
	}
}

func TestLoadAllEventsMultipleRounds(t *testing.T) {
	tmpDir := t.TempDir()
	storage := NewStorage(tmpDir)
	err := storage.EnsureDirectories()
	if err != nil {
		t.Fatalf("EnsureDirectories() error = %v", err)
	}

	// Add initial game events (game init and multiple round start/close events)
	scopeLevel := domain.ScopeTask
	blockDuration := 4
	gameEvent1 := domain.GameEvent{
		Timestamp: time.Date(2024, 1, 15, 8, 0, 0, 0, time.UTC),
		Type:      domain.EventGameInit,
		Data: domain.EventData{
			ScopeLevel:    &scopeLevel,
			BlockDuration: &blockDuration,
		},
	}

	roundID1 := "2024-01-15"
	roundStartEvent1 := domain.GameEvent{
		Timestamp: time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC),
		Type:      domain.EventRoundStart,
		Data: domain.EventData{
			RoundID: &roundID1,
		},
	}

	roundCloseEvent1 := domain.GameEvent{
		Timestamp: time.Date(2024, 1, 15, 17, 0, 0, 0, time.UTC),
		Type:      domain.EventRoundClose,
		Data: domain.EventData{
			RoundID: &roundID1,
		},
	}

	roundID2 := "2024-01-22"
	roundStartEvent2 := domain.GameEvent{
		Timestamp: time.Date(2024, 1, 22, 9, 0, 0, 0, time.UTC),
		Type:      domain.EventRoundStart,
		Data: domain.EventData{
			RoundID: &roundID2,
		},
	}

	roundCloseEvent2 := domain.GameEvent{
		Timestamp: time.Date(2024, 1, 22, 17, 30, 0, 0, time.UTC),
		Type:      domain.EventRoundClose,
		Data: domain.EventData{
			RoundID: &roundID2,
		},
	}

	// Add all game events
	allGameEvents := []domain.GameEvent{gameEvent1, roundStartEvent1, roundCloseEvent1, roundStartEvent2, roundCloseEvent2}
	for _, event := range allGameEvents {
		err = storage.AppendGameEvent(event)
		if err != nil {
			t.Fatalf("AppendGameEvent() error = %v", err)
		}
	}

	// Create first round with multiple events
	round1 := domain.Round{
		ID:        roundID1,
		Status:    "closed",
		StartedAt: time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC),
		Events: []domain.RoundEvent{
			{
				Timestamp:    time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
				Type:         domain.EventScore,
				Player:       "alice",
				BlocksBid:    &[]int{2}[0],
				BlocksActual: &[]int{2}[0],
				Size:         tshirtPtr(domain.SizeM),
				Points:       2,
				Status:       &[]string{string(domain.StatusHit)}[0],
			},
			{
				Timestamp: time.Date(2024, 1, 15, 14, 15, 0, 0, time.UTC),
				Type:      domain.EventBonus,
				Player:    "bob",
				Points:    25,
				BonusType: bonusPtr(domain.BonusAutonomous),
			},
			{
				Timestamp:    time.Date(2024, 1, 15, 15, 45, 0, 0, time.UTC),
				Type:         domain.EventScore,
				Player:       "charlie",
				BlocksBid:    &[]int{3}[0],
				BlocksActual: &[]int{4}[0],
				Size:         tshirtPtr(domain.SizeL),
				Points:       2,
				Status:       &[]string{string(domain.StatusMiss)}[0],
			},
		},
	}

	// Create second round with different events
	round2 := domain.Round{
		ID:        roundID2,
		Status:    "closed",
		StartedAt: time.Date(2024, 1, 22, 9, 0, 0, 0, time.UTC),
		Events: []domain.RoundEvent{
			{
				Timestamp:    time.Date(2024, 1, 22, 11, 0, 0, 0, time.UTC),
				Type:         domain.EventScore,
				Player:       "alice",
				BlocksBid:    &[]int{1}[0],
				BlocksActual: &[]int{1}[0],
				Size:         tshirtPtr(domain.SizeXL),
				Points:       16,
				Status:       &[]string{string(domain.StatusHit)}[0],
			},
			{
				Timestamp:    time.Date(2024, 1, 22, 13, 30, 0, 0, time.UTC),
				Type:         domain.EventScore,
				Player:       "bob",
				BlocksBid:    &[]int{2}[0],
				BlocksActual: &[]int{1}[0],
				Size:         tshirtPtr(domain.SizeS),
				Points:       2,
				Status:       &[]string{string(domain.StatusBeat)}[0],
			},
			{
				Timestamp: time.Date(2024, 1, 22, 16, 0, 0, 0, time.UTC),
				Type:      domain.EventBonus,
				Player:    "charlie",
				Points:    10,
				BonusType: bonusPtr(domain.BonusHumanLoop),
			},
		},
	}

	// Save both rounds
	err = storage.SaveRound(round1)
	if err != nil {
		t.Fatalf("SaveRound(round1) error = %v", err)
	}

	err = storage.SaveRound(round2)
	if err != nil {
		t.Fatalf("SaveRound(round2) error = %v", err)
	}

	// Test LoadAllEvents merges and sorts correctly
	events, err := storage.LoadAllEvents()
	if err != nil {
		t.Fatalf("LoadAllEvents() error = %v", err)
	}

	// Should have 5 game events + 6 round events = 11 total events
	expectedEventCount := 11
	if len(events) != expectedEventCount {
		t.Errorf("LoadAllEvents() len = %d, want %d", len(events), expectedEventCount)
		for i, event := range events {
			t.Logf("Event %d: %s - %s (%s)", i, event.Timestamp.Format("15:04:05"), event.Description, event.Source)
		}
	}

	// Validate chronological ordering by checking timestamps
	for i := 1; i < len(events); i++ {
		if events[i-1].Timestamp.After(events[i].Timestamp) {
			t.Errorf("Events not in chronological order at index %d: %s > %s", 
				i, events[i-1].Timestamp.Format(time.RFC3339), events[i].Timestamp.Format(time.RFC3339))
		}
	}

	// Validate specific expected events exist
	expectedEvents := map[string]bool{
		"Game initialized: task scope, 4h blocks":                      false,
		"Round 2024-01-15 started":                                     false,
		"@alice scored 2 points (M task, 2/2 blocks, hit)":           false,
		"@bob awarded 25 points (autonomous_automation)":              false,
		"@charlie scored 2 points (L task, 3/4 blocks, miss)":        false,
		"Round 2024-01-15 closed":                                     false,
		"Round 2024-01-22 started":                                    false,
		"@alice scored 16 points (XL task, 1/1 blocks, hit)":         false,
		"@bob scored 2 points (S task, 2/1 blocks, beat)":            false,
		"@charlie awarded 10 points (human_in_loop)":                  false,
		"Round 2024-01-22 closed":                                     false,
	}

	for _, event := range events {
		if _, exists := expectedEvents[event.Description]; exists {
			expectedEvents[event.Description] = true
		}
	}

	for desc, found := range expectedEvents {
		if !found {
			t.Errorf("Expected event not found: %s", desc)
		}
	}

	// Test filtering by source type
	var gameEvents []domain.LogEntry
	var roundEvents []domain.LogEntry
	
	for _, event := range events {
		switch event.Source {
		case "game":
			gameEvents = append(gameEvents, event)
		case "rounds":
			roundEvents = append(roundEvents, event)
		}
	}

	if len(gameEvents) != 5 {
		t.Errorf("Game events count = %d, want 5", len(gameEvents))
	}

	if len(roundEvents) != 6 {
		t.Errorf("Round events count = %d, want 6", len(roundEvents))
	}
}

func TestLoadAllEventsWithCurrentRound(t *testing.T) {
	tmpDir := t.TempDir()
	storage := NewStorage(tmpDir)
	err := storage.EnsureDirectories()
	if err != nil {
		t.Fatalf("EnsureDirectories() error = %v", err)
	}

	// Create a completed round
	completedRound := domain.Round{
		ID:        "2024-01-15",
		Status:    "closed",
		StartedAt: time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC),
		Events: []domain.RoundEvent{
			{
				Timestamp: time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
				Type:      domain.EventScore,
				Player:    "alice",
				Points:    5,
			},
		},
	}

	// Create a current active round
	currentRound := domain.Round{
		ID:        "2024-01-22",
		Status:    "active",
		StartedAt: time.Date(2024, 1, 22, 9, 0, 0, 0, time.UTC),
		Events: []domain.RoundEvent{
			{
				Timestamp: time.Date(2024, 1, 22, 11, 0, 0, 0, time.UTC),
				Type:      domain.EventScore,
				Player:    "bob",
				Points:    8,
			},
		},
	}

	// Save completed round and current round
	err = storage.SaveRound(completedRound)
	if err != nil {
		t.Fatalf("SaveRound(completed) error = %v", err)
	}

	err = storage.SaveCurrentRound(currentRound)
	if err != nil {
		t.Fatalf("SaveCurrentRound() error = %v", err)
	}

	// LoadAllEvents should include both completed and current round events
	events, err := storage.LoadAllEvents()
	if err != nil {
		t.Fatalf("LoadAllEvents() error = %v", err)
	}

	// Should have events from both rounds
	if len(events) != 2 {
		t.Errorf("LoadAllEvents() len = %d, want 2", len(events))
	}

	// Check that both players' events are present
	aliceFound := false
	bobFound := false
	for _, event := range events {
		if strings.Contains(event.Description, "@alice") && strings.Contains(event.Description, "5 points") {
			aliceFound = true
		}
		if strings.Contains(event.Description, "@bob") && strings.Contains(event.Description, "8 points") {
			bobFound = true
		}
	}

	if !aliceFound {
		t.Errorf("Alice's event from completed round not found")
	}
	if !bobFound {
		t.Errorf("Bob's event from current round not found")
	}
}

func tshirtPtr(t domain.TShirtSize) *domain.TShirtSize {
	return &t
}

func bonusPtr(b domain.BonusType) *domain.BonusType {
	return &b
}