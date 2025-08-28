package commands

import (
	"fmt"
	"strconv"
	"time"

	"github.com/spf13/cobra"
	"velocity-poker/internal/domain"
)

func NewRulesCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rules",
		Short: "Manage game configuration rules",
		Long: `Manage game configuration including scope level and block duration.

Available subcommands:
  set      Set a configuration value
  show     Show current configuration  
  history  Show configuration change history`,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Available subcommands: set, show, history")
		},
	}

	cmd.AddCommand(newRulesSetCommand())
	cmd.AddCommand(newRulesShowCommand())
	cmd.AddCommand(newRulesHistoryCommand())

	return cmd
}

func newRulesSetCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set <field> <value>",
		Short: "Set a configuration value",
		Long: `Set a configuration field to a new value.

Valid fields:
  scope_level      task|story|epic
  block_duration   integer (hours per block)

Examples:
  vp rules set scope_level story
  vp rules set block_duration 3`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			field := args[0]
			value := args[1]

			databasePath, _ := cmd.Parent().Flags().GetString("database")
			storage := getStorage(databasePath)

			config, err := storage.LoadConfig()
			if err != nil {
				return fmt.Errorf("error loading config: %s\nHint: Run 'vp init' first to initialize the game", err.Error())
			}

			oldConfig := config

			switch field {
			case "scope_level":
				scope := domain.ScopeLevel(value)
				if !scope.Valid() {
					return fmt.Errorf("invalid scope level '%s'. Must be one of: task, story, epic", value)
				}
				config.ScopeLevel = scope

			case "block_duration":
				duration, err := strconv.Atoi(value)
				if err != nil || duration <= 0 {
					return fmt.Errorf("block_duration must be a positive integer, got '%s'", value)
				}
				config.BlockDuration = duration

			default:
				return fmt.Errorf("unknown field '%s'. Valid fields: scope_level, block_duration", field)
			}

			if err := storage.SaveConfig(config); err != nil {
				return fmt.Errorf("error saving config: %s", err.Error())
			}

			var oldValue, newValue string
			switch field {
			case "scope_level":
				oldValue = string(oldConfig.ScopeLevel)
				newValue = string(config.ScopeLevel)
			case "block_duration":
				oldValue = strconv.Itoa(oldConfig.BlockDuration)
				newValue = strconv.Itoa(config.BlockDuration)
			}

			event := domain.GameEvent{
				Timestamp: time.Now(),
				Type:      domain.EventConfigChange,
				Data: domain.EventData{
					Field:    &field,
					OldValue: &oldValue,
					NewValue: &newValue,
				},
			}

			if err := storage.AppendGameEvent(event); err != nil {
				fmt.Printf("Warning: Failed to log config change: %s\n", err.Error())
			}

			fmt.Printf("Configuration updated successfully!\n")
			fmt.Printf("%s: %s -> %s\n", field, oldValue, newValue)

			return nil
		},
	}

	return cmd
}

func newRulesShowCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show",
		Short: "Show current configuration",
		Long:  `Display current game configuration including scope level and block duration.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			databasePath, _ := cmd.Parent().Flags().GetString("database")
			storage := getStorage(databasePath)

			config, err := storage.LoadConfig()
			if err != nil {
				return fmt.Errorf("error loading config: %s\nHint: Run 'vp init' first to initialize the game", err.Error())
			}

			fmt.Printf("Current Game Configuration:\n")
			fmt.Printf("  Scope Level: %s (%dx multiplier)\n", config.ScopeLevel, config.ScopeLevel.Multiplier())
			fmt.Printf("  Block Duration: %d hours\n", config.BlockDuration)

			return nil
		},
	}

	return cmd
}

func newRulesHistoryCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "history",
		Short: "Show configuration change history",
		Long:  `Show the history of all configuration changes made to the game.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			databasePath, _ := cmd.Parent().Flags().GetString("database")
			storage := getStorage(databasePath)

			events, err := storage.LoadGameEvents()
			if err != nil {
				return fmt.Errorf("error loading game events: %s", err.Error())
			}

			fmt.Printf("Configuration History:\n")
			fmt.Printf("%-20s %-15s %-20s %-10s %-10s\n", "Timestamp", "Event Type", "Field", "Old Value", "New Value")
			fmt.Printf("%-20s %-15s %-20s %-10s %-10s\n", "--------------------", "---------------", "--------------------", "----------", "----------")

			for _, event := range events {
				timestamp := event.Timestamp.Format("2006-01-02 15:04:05")
				eventType := string(event.Type)

				if event.Type == domain.EventGameInit {
					scopeLevel := ""
					blockDuration := ""
					if event.Data.ScopeLevel != nil {
						scopeLevel = string(*event.Data.ScopeLevel)
					}
					if event.Data.BlockDuration != nil {
						blockDuration = strconv.Itoa(*event.Data.BlockDuration)
					}
					fmt.Printf("%-20s %-15s %-20s %-10s %-10s\n", timestamp, eventType, "scope_level", "", scopeLevel)
					fmt.Printf("%-20s %-15s %-20s %-10s %-10s\n", "", "", "block_duration", "", blockDuration)
				} else if event.Type == domain.EventConfigChange {
					field := ""
					oldValue := ""
					newValue := ""
					if event.Data.Field != nil {
						field = *event.Data.Field
					}
					if event.Data.OldValue != nil {
						oldValue = *event.Data.OldValue
					}
					if event.Data.NewValue != nil {
						newValue = *event.Data.NewValue
					}
					fmt.Printf("%-20s %-15s %-20s %-10s %-10s\n", timestamp, eventType, field, oldValue, newValue)
				}
			}

			return nil
		},
	}

	return cmd
}