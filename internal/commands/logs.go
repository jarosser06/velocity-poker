package commands

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"velocity-poker/internal/domain"
)

func NewLogsCommand() *cobra.Command {
	var logType string
	var tail, head int

	cmd := &cobra.Command{
		Use:   "logs",
		Short: "Display system event logs",
		Long: `Display all system events in chronological order.

By default, shows all events from game and round logs merged and sorted by timestamp.
Use --type to filter by specific log types, and --head/--tail to limit entries.

Examples:
  vp logs                    # All events merged and sorted by time
  vp logs --type game        # Only game events (config changes, round lifecycle)
  vp logs --type rounds      # Only round events (scoring, bonuses)
  vp logs --tail 10          # Last 10 events from merged timeline
  vp logs --head 5           # First 5 events from merged timeline
  vp logs --type game --tail 3  # Last 3 game events only`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Validate log type
			if logType != "" && logType != "game" && logType != "rounds" {
				return fmt.Errorf("invalid log type '%s'. Must be 'game' or 'rounds'", logType)
			}

			// Validate head/tail combination
			if head > 0 && tail > 0 {
				return fmt.Errorf("cannot specify both --head and --tail")
			}

			databasePath, _ := cmd.Flags().GetString("database")
			storage := getStorage(databasePath)

			// Load all events
			allEvents, err := storage.LoadAllEvents()
			if err != nil {
				return fmt.Errorf("error loading events: %s", err.Error())
			}

			if len(allEvents) == 0 {
				fmt.Println("No events found")
				return nil
			}

			// Apply type filter
			var filteredEvents []domain.LogEntry
			if logType != "" {
				for _, event := range allEvents {
					if event.Source == logType {
						filteredEvents = append(filteredEvents, event)
					}
				}
			} else {
				filteredEvents = allEvents
			}

			if len(filteredEvents) == 0 {
				fmt.Printf("No events found for type: %s\n", logType)
				return nil
			}

			// Apply head/tail limits
			var displayEvents []domain.LogEntry
			switch {
			case head > 0:
				if head > len(filteredEvents) {
					head = len(filteredEvents)
				}
				displayEvents = filteredEvents[:head]
			case tail > 0:
				if tail > len(filteredEvents) {
					tail = len(filteredEvents)
				}
				start := len(filteredEvents) - tail
				displayEvents = filteredEvents[start:]
			default:
				displayEvents = filteredEvents
			}

			// Display events
			displayLogEvents(displayEvents)

			return nil
		},
	}

	cmd.Flags().StringVar(&logType, "type", "", "Filter by log type (game, rounds)")
	cmd.Flags().IntVar(&tail, "tail", 0, "Show last N entries")
	cmd.Flags().IntVar(&head, "head", 0, "Show first N entries")

	return cmd
}

func displayLogEvents(events []domain.LogEntry) {
	fmt.Printf("%-20s %-8s %s\n", "Timestamp", "Type", "Details")
	fmt.Printf("%-20s %-8s %s\n", "--------------------", "--------", strings.Repeat("-", 50))

	for _, event := range events {
		timestamp := event.Timestamp.Format("2006-01-02 15:04:05")
		fmt.Printf("%-20s %-8s %s\n", timestamp, event.Source, event.Description)
	}
}