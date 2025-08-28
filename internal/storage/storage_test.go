package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"velocity-poker/internal/domain"
)

func TestNewStorage(t *testing.T) {
	tmpDir := t.TempDir()
	storage := NewStorage(tmpDir)

	if storage.basePath != tmpDir {
		t.Errorf("NewStorage() basePath = %s, want %s", storage.basePath, tmpDir)
	}
}

func TestEnsureDirectories(t *testing.T) {
	tmpDir := t.TempDir()
	storage := NewStorage(tmpDir)

	err := storage.EnsureDirectories()
	if err != nil {
		t.Fatalf("EnsureDirectories() error = %v", err)
	}

	roundsDir := filepath.Join(tmpDir, "rounds")
	if _, err := os.Stat(roundsDir); os.IsNotExist(err) {
		t.Errorf("rounds directory was not created")
	}
}

func TestSaveAndLoadConfig(t *testing.T) {
	tmpDir := t.TempDir()
	storage := NewStorage(tmpDir)
	err := storage.EnsureDirectories()
	if err != nil {
		t.Fatalf("EnsureDirectories() error = %v", err)
	}

	config := domain.GameConfig{
		ScopeLevel:    domain.ScopeTask,
		BlockDuration: 4,
	}

	err = storage.SaveConfig(config)
	if err != nil {
		t.Fatalf("SaveConfig() error = %v", err)
	}

	loadedConfig, err := storage.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if loadedConfig.ScopeLevel != config.ScopeLevel {
		t.Errorf("LoadConfig() ScopeLevel = %v, want %v", loadedConfig.ScopeLevel, config.ScopeLevel)
	}
	if loadedConfig.BlockDuration != config.BlockDuration {
		t.Errorf("LoadConfig() BlockDuration = %v, want %v", loadedConfig.BlockDuration, config.BlockDuration)
	}
}

func TestAppendAndLoadGameEvents(t *testing.T) {
	tmpDir := t.TempDir()
	storage := NewStorage(tmpDir)
	err := storage.EnsureDirectories()
	if err != nil {
		t.Fatalf("EnsureDirectories() error = %v", err)
	}

	scopeTasks := domain.ScopeTask
	event1 := domain.GameEvent{
		Timestamp: time.Now(),
		Type:      domain.EventGameInit,
		Data: domain.EventData{
			ScopeLevel: &scopeTasks,
		},
	}

	event2 := domain.GameEvent{
		Timestamp: time.Now(),
		Type:      domain.EventConfigChange,
		Data: domain.EventData{
			Field:    strPtr("scope_level"),
			OldValue: strPtr("tasks"),
			NewValue: strPtr("stories"),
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

	events, err := storage.LoadGameEvents()
	if err != nil {
		t.Fatalf("LoadGameEvents() error = %v", err)
	}

	if len(events) != 2 {
		t.Errorf("LoadGameEvents() len = %d, want 2", len(events))
	}

	if events[0].Type != domain.EventGameInit {
		t.Errorf("events[0].Type = %v, want %v", events[0].Type, domain.EventGameInit)
	}

	if events[1].Type != domain.EventConfigChange {
		t.Errorf("events[1].Type = %v, want %v", events[1].Type, domain.EventConfigChange)
	}
}

func TestSaveAndLoadRound(t *testing.T) {
	tmpDir := t.TempDir()
	storage := NewStorage(tmpDir)
	err := storage.EnsureDirectories()
	if err != nil {
		t.Fatalf("EnsureDirectories() error = %v", err)
	}

	round := domain.Round{
		ID:        "2024-01-15",
		Status:    "closed",
		StartedAt: time.Now(),
		Events: []domain.RoundEvent{
			{
				Timestamp: time.Now(),
				Type:      domain.EventScore,
				Player:    "test",
				Points:    4,
			},
		},
	}

	err = storage.SaveRound(round)
	if err != nil {
		t.Fatalf("SaveRound() error = %v", err)
	}

	loadedRound, err := storage.LoadRound("2024-01-15")
	if err != nil {
		t.Fatalf("LoadRound() error = %v", err)
	}

	if loadedRound.ID != round.ID {
		t.Errorf("LoadRound() ID = %v, want %v", loadedRound.ID, round.ID)
	}
	if loadedRound.Status != round.Status {
		t.Errorf("LoadRound() Status = %v, want %v", loadedRound.Status, round.Status)
	}
	if len(loadedRound.Events) != 1 {
		t.Errorf("LoadRound() Events len = %d, want 1", len(loadedRound.Events))
	}
}

func TestSaveAndLoadCurrentRound(t *testing.T) {
	tmpDir := t.TempDir()
	storage := NewStorage(tmpDir)
	err := storage.EnsureDirectories()
	if err != nil {
		t.Fatalf("EnsureDirectories() error = %v", err)
	}

	round := domain.Round{
		ID:        "2024-01-15",
		Status:    "active",
		StartedAt: time.Now(),
		Events:    []domain.RoundEvent{},
	}

	err = storage.SaveCurrentRound(round)
	if err != nil {
		t.Fatalf("SaveCurrentRound() error = %v", err)
	}

	loadedRound, err := storage.LoadCurrentRound()
	if err != nil {
		t.Fatalf("LoadCurrentRound() error = %v", err)
	}

	if loadedRound.ID != round.ID {
		t.Errorf("LoadCurrentRound() ID = %v, want %v", loadedRound.ID, round.ID)
	}
	if loadedRound.Status != round.Status {
		t.Errorf("LoadCurrentRound() Status = %v, want %v", loadedRound.Status, round.Status)
	}
}

func TestDeleteCurrentRound(t *testing.T) {
	tmpDir := t.TempDir()
	storage := NewStorage(tmpDir)
	err := storage.EnsureDirectories()
	if err != nil {
		t.Fatalf("EnsureDirectories() error = %v", err)
	}

	round := domain.Round{
		ID:        "2024-01-15",
		Status:    "active",
		StartedAt: time.Now(),
		Events:    []domain.RoundEvent{},
	}

	err = storage.SaveCurrentRound(round)
	if err != nil {
		t.Fatalf("SaveCurrentRound() error = %v", err)
	}

	err = storage.DeleteCurrentRound()
	if err != nil {
		t.Fatalf("DeleteCurrentRound() error = %v", err)
	}

	_, err = storage.LoadCurrentRound()
	if err == nil {
		t.Errorf("LoadCurrentRound() should fail after deletion")
	}
}

func TestListRounds(t *testing.T) {
	tmpDir := t.TempDir()
	storage := NewStorage(tmpDir)
	err := storage.EnsureDirectories()
	if err != nil {
		t.Fatalf("EnsureDirectories() error = %v", err)
	}

	rounds := []domain.Round{
		{ID: "2024-01-15", Status: "closed", StartedAt: time.Now()},
		{ID: "2024-01-22", Status: "closed", StartedAt: time.Now()},
	}

	for _, round := range rounds {
		err = storage.SaveRound(round)
		if err != nil {
			t.Fatalf("SaveRound() error = %v", err)
		}
	}

	roundIDs, err := storage.ListRounds()
	if err != nil {
		t.Fatalf("ListRounds() error = %v", err)
	}

	if len(roundIDs) != 2 {
		t.Errorf("ListRounds() len = %d, want 2", len(roundIDs))
	}
}


func TestGenerateRoundID(t *testing.T) {
	tmpDir := t.TempDir()
	storage := NewStorage(tmpDir)

	roundID := storage.GenerateRoundID()

	expectedFormat := time.Now().Format("2006-01-02")
	if roundID != expectedFormat {
		t.Errorf("GenerateRoundID() = %s, want format like %s", roundID, expectedFormat)
	}
}

func strPtr(s string) *string {
	return &s
}