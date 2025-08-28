package commands

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"velocity-poker/internal/domain"
)

func NewInitCommand() *cobra.Command {
	var scopeLevel string
	var blockDuration int

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize a new velocity poker game",
		Long: `Creates initial game structure and config files.

The init command sets up the basic game configuration including
the scope level (task, story, or epic) and block duration in hours.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if blockDuration <= 0 {
				return fmt.Errorf("--block-duration must be a positive integer")
			}

			scope := domain.ScopeLevel(scopeLevel)
			if !scope.Valid() {
				return fmt.Errorf("invalid scope level '%s'. Must be one of: task, story, epic", scopeLevel)
			}

			databasePath, _ := cmd.Flags().GetString("database")
			storage := getStorage(databasePath)

			if err := storage.EnsureDirectories(); err != nil {
				return fmt.Errorf("error creating directories: %s", err.Error())
			}

			config := domain.GameConfig{
				ScopeLevel:    scope,
				BlockDuration: blockDuration,
			}

			if err := storage.SaveConfig(config); err != nil {
				return fmt.Errorf("error saving config: %s", err.Error())
			}

			event := domain.GameEvent{
				Timestamp: time.Now(),
				Type:      domain.EventGameInit,
				Data: domain.EventData{
					ScopeLevel:    &config.ScopeLevel,
					BlockDuration: &config.BlockDuration,
				},
			}

			if err := storage.AppendGameEvent(event); err != nil {
				return fmt.Errorf("error logging game init event: %s", err.Error())
			}

			fmt.Printf("Velocity poker game initialized successfully!\n")
			fmt.Printf("Scope level: %s\n", config.ScopeLevel)
			fmt.Printf("Block duration: %d hours\n", config.BlockDuration)
			fmt.Printf("Database path: %s\n", getStoragePath(databasePath))

			return nil
		},
	}

	cmd.Flags().StringVar(&scopeLevel, "scope-level", "task", "Scope level (task, story, epic)")
	cmd.Flags().IntVar(&blockDuration, "block-duration", 4, "Hours per block")

	return cmd
}