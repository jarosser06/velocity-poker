package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"velocity-poker/internal/domain"
)

type Storage struct {
	basePath string
}

func NewStorage(basePath string) *Storage {
	return &Storage{basePath: basePath}
}

func (s *Storage) EnsureDirectories() error {
	dirs := []string{
		s.basePath,
		filepath.Join(s.basePath, "rounds"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	return nil
}

func (s *Storage) SaveConfig(config domain.GameConfig) error {
	configFile := filepath.Join(s.basePath, "config.json")
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

func (s *Storage) LoadConfig() (domain.GameConfig, error) {
	configFile := filepath.Join(s.basePath, "config.json")
	data, err := os.ReadFile(configFile)
	if err != nil {
		return domain.GameConfig{}, fmt.Errorf("failed to read config file: %w", err)
	}

	var config domain.GameConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return domain.GameConfig{}, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return config, nil
}

func (s *Storage) AppendGameEvent(event domain.GameEvent) error {
	logFile := filepath.Join(s.basePath, "game.log")
	
	var events []domain.GameEvent
	if data, err := os.ReadFile(logFile); err == nil {
		if err := json.Unmarshal(data, &events); err != nil {
			return fmt.Errorf("failed to unmarshal existing log: %w", err)
		}
	}

	events = append(events, event)
	data, err := json.MarshalIndent(events, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal events: %w", err)
	}

	if err := os.WriteFile(logFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write log file: %w", err)
	}

	return nil
}

func (s *Storage) LoadGameEvents() ([]domain.GameEvent, error) {
	logFile := filepath.Join(s.basePath, "game.log")
	data, err := os.ReadFile(logFile)
	if os.IsNotExist(err) {
		return []domain.GameEvent{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read log file: %w", err)
	}

	var events []domain.GameEvent
	if err := json.Unmarshal(data, &events); err != nil {
		return nil, fmt.Errorf("failed to unmarshal events: %w", err)
	}

	return events, nil
}

func (s *Storage) SaveRound(round domain.Round) error {
	roundFile := filepath.Join(s.basePath, "rounds", round.ID+".json")
	data, err := json.MarshalIndent(round, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal round: %w", err)
	}

	if err := os.WriteFile(roundFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write round file: %w", err)
	}

	return nil
}

func (s *Storage) LoadRound(roundID string) (domain.Round, error) {
	roundFile := filepath.Join(s.basePath, "rounds", roundID+".json")
	data, err := os.ReadFile(roundFile)
	if err != nil {
		return domain.Round{}, fmt.Errorf("failed to read round file: %w", err)
	}

	var round domain.Round
	if err := json.Unmarshal(data, &round); err != nil {
		return domain.Round{}, fmt.Errorf("failed to unmarshal round: %w", err)
	}

	return round, nil
}

func (s *Storage) LoadCurrentRound() (domain.Round, error) {
	currentFile := filepath.Join(s.basePath, "rounds", "current.json")
	data, err := os.ReadFile(currentFile)
	if err != nil {
		return domain.Round{}, fmt.Errorf("failed to read current round file: %w", err)
	}

	var round domain.Round
	if err := json.Unmarshal(data, &round); err != nil {
		return domain.Round{}, fmt.Errorf("failed to unmarshal current round: %w", err)
	}

	return round, nil
}

func (s *Storage) SaveCurrentRound(round domain.Round) error {
	currentFile := filepath.Join(s.basePath, "rounds", "current.json")
	data, err := json.MarshalIndent(round, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal current round: %w", err)
	}

	if err := os.WriteFile(currentFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write current round file: %w", err)
	}

	return nil
}

func (s *Storage) DeleteCurrentRound() error {
	currentFile := filepath.Join(s.basePath, "rounds", "current.json")
	if err := os.Remove(currentFile); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete current round file: %w", err)
	}
	return nil
}

func (s *Storage) ListRounds() ([]string, error) {
	roundsDir := filepath.Join(s.basePath, "rounds")
	entries, err := os.ReadDir(roundsDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read rounds directory: %w", err)
	}

	var rounds []string
	for _, entry := range entries {
		if entry.IsDir() || entry.Name() == "current.json" {
			continue
		}
		
		if filepath.Ext(entry.Name()) == ".json" {
			roundID := entry.Name()[:len(entry.Name())-5] // Remove .json extension
			rounds = append(rounds, roundID)
		}
	}

	return rounds, nil
}


func (s *Storage) GenerateRoundID() string {
	return time.Now().Format("2006-01-02")
}

func (s *Storage) LoadAllEvents() ([]domain.LogEntry, error) {
	var allEntries []domain.LogEntry

	// Load game events
	gameEvents, err := s.LoadGameEvents()
	if err != nil {
		// Don't fail if no game log exists yet
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to load game events: %w", err)
		}
	}

	// Convert game events to log entries
	for _, event := range gameEvents {
		entry := domain.LogEntry{
			Timestamp: event.Timestamp,
			Source:    "game",
			Description: s.formatGameEvent(event),
		}
		allEntries = append(allEntries, entry)
	}

	// Load round events from completed rounds
	roundIDs, err := s.ListRounds()
	if err != nil {
		return nil, fmt.Errorf("failed to list rounds: %w", err)
	}

	for _, roundID := range roundIDs {
		round, err := s.LoadRound(roundID)
		if err != nil {
			continue // Skip rounds that can't be loaded
		}

		for _, event := range round.Events {
			entry := domain.LogEntry{
				Timestamp: event.Timestamp,
				Source:    "rounds",
				Description: s.formatRoundEvent(event),
			}
			allEntries = append(allEntries, entry)
		}
	}

	// Load current round events
	currentRound, err := s.LoadCurrentRound()
	if err == nil {
		for _, event := range currentRound.Events {
			entry := domain.LogEntry{
				Timestamp: event.Timestamp,
				Source:    "rounds",
				Description: s.formatRoundEvent(event),
			}
			allEntries = append(allEntries, entry)
		}
	}

	// Sort all entries by timestamp
	return s.sortLogEntries(allEntries), nil
}

func (s *Storage) formatGameEvent(event domain.GameEvent) string {
	switch event.Type {
	case domain.EventGameInit:
		scopeLevel := "unknown"
		blockDuration := "unknown"
		if event.Data.ScopeLevel != nil {
			scopeLevel = string(*event.Data.ScopeLevel)
		}
		if event.Data.BlockDuration != nil {
			blockDuration = fmt.Sprintf("%d", *event.Data.BlockDuration)
		}
		return fmt.Sprintf("Game initialized: %s scope, %sh blocks", scopeLevel, blockDuration)

	case domain.EventConfigChange:
		field := "unknown"
		oldValue := "unknown"
		newValue := "unknown"
		if event.Data.Field != nil {
			field = *event.Data.Field
		}
		if event.Data.OldValue != nil {
			oldValue = *event.Data.OldValue
		}
		if event.Data.NewValue != nil {
			newValue = *event.Data.NewValue
		}
		return fmt.Sprintf("Config changed: %s %s → %s", field, oldValue, newValue)

	case domain.EventRoundStart:
		roundID := "unknown"
		if event.Data.RoundID != nil {
			roundID = *event.Data.RoundID
		}
		return fmt.Sprintf("Round %s started", roundID)

	case domain.EventRoundClose:
		roundID := "unknown"
		if event.Data.RoundID != nil {
			roundID = *event.Data.RoundID
		}
		return fmt.Sprintf("Round %s closed", roundID)

	default:
		return fmt.Sprintf("Unknown game event: %s", event.Type)
	}
}

func (s *Storage) formatRoundEvent(event domain.RoundEvent) string {
	switch event.Type {
	case domain.EventScore:
		size := "unknown"
		bid := "?"
		actual := "?"
		status := "unknown"

		if event.Size != nil {
			size = string(*event.Size)
		}
		if event.BlocksBid != nil {
			bid = fmt.Sprintf("%d", *event.BlocksBid)
		}
		if event.BlocksActual != nil {
			actual = fmt.Sprintf("%d", *event.BlocksActual)
		}
		if event.Status != nil {
			status = *event.Status
		}

		return fmt.Sprintf("@%s scored %d points (%s task, %s/%s blocks, %s)", 
			event.Player, event.Points, size, bid, actual, status)

	case domain.EventBonus:
		bonusType := "unknown"
		if event.BonusType != nil {
			bonusType = string(*event.BonusType)
		}
		return fmt.Sprintf("@%s awarded %d points (%s)", 
			event.Player, event.Points, bonusType)

	default:
		return fmt.Sprintf("@%s: unknown event (%s, %d points)", 
			event.Player, event.Type, event.Points)
	}
}

func (s *Storage) sortLogEntries(entries []domain.LogEntry) []domain.LogEntry {
	// Simple bubble sort by timestamp (could use sort.Slice but keeping it simple)
	n := len(entries)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if entries[j].Timestamp.After(entries[j+1].Timestamp) {
				entries[j], entries[j+1] = entries[j+1], entries[j]
			}
		}
	}
	return entries
}