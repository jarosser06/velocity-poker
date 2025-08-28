package commands

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"velocity-poker/internal/domain"
)

func NewRoundCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "round",
		Short: "Manage game rounds",
		Long: `Manage game rounds including starting, closing, and viewing round status.

Available subcommands:
  start    Start a new round
  close    Close the current round
  status   Show current round status
  stats    Show current round statistics
  list     List all rounds`,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Available subcommands: start, close, status, stats, list")
		},
	}

	cmd.AddCommand(newRoundStartCommand())
	cmd.AddCommand(newRoundCloseCommand())
	cmd.AddCommand(newRoundStatusCommand())
	cmd.AddCommand(newRoundStatsCommand())
	cmd.AddCommand(newRoundListCommand())

	return cmd
}

func newRoundStartCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "start",
		Short: "Start a new round",
		Long:  `Start a new game round. Only one round can be active at a time.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			databasePath, _ := cmd.Parent().Flags().GetString("database")
			storage := getStorage(databasePath)

			_, err := storage.LoadCurrentRound()
			if err == nil {
				return fmt.Errorf("a round is already active. Close the current round before starting a new one")
			}

			roundID := storage.GenerateRoundID()
			round := domain.Round{
				ID:        roundID,
				Status:    "active",
				StartedAt: time.Now(),
				Events:    []domain.RoundEvent{},
			}

			if err := storage.SaveCurrentRound(round); err != nil {
				return fmt.Errorf("error saving current round: %s", err.Error())
			}

			event := domain.GameEvent{
				Timestamp: time.Now(),
				Type:      domain.EventRoundStart,
				Data: domain.EventData{
					RoundID: &roundID,
				},
			}

			if err := storage.AppendGameEvent(event); err != nil {
				fmt.Printf("Warning: Failed to log round start: %s\n", err.Error())
			}

			fmt.Printf("Round %s started successfully!\n", roundID)
			return nil
		},
	}

	return cmd
}

func newRoundCloseCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "close",
		Short: "Close the current round",
		Long:  `Close the current active round and save it to history.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			databasePath, _ := cmd.Parent().Flags().GetString("database")
			storage := getStorage(databasePath)

			round, err := storage.LoadCurrentRound()
			if err != nil {
				return fmt.Errorf("no active round found. Start a round first")
			}

			closedAt := time.Now()
			round.Status = "closed"
			round.ClosedAt = &closedAt

			if err := storage.SaveRound(round); err != nil {
				return fmt.Errorf("error saving closed round: %s", err.Error())
			}

			if err := storage.DeleteCurrentRound(); err != nil {
				fmt.Printf("Warning: Failed to delete current round file: %s\n", err.Error())
			}

			event := domain.GameEvent{
				Timestamp: time.Now(),
				Type:      domain.EventRoundClose,
				Data: domain.EventData{
					RoundID: &round.ID,
				},
			}

			if err := storage.AppendGameEvent(event); err != nil {
				fmt.Printf("Warning: Failed to log round close: %s\n", err.Error())
			}

			fmt.Printf("Round %s closed successfully!\n", round.ID)
			return nil
		},
	}

	return cmd
}

func newRoundStatusCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show current round status",
		Long:  `Show information about the current active round including duration and event count.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			databasePath, _ := cmd.Parent().Flags().GetString("database")
			storage := getStorage(databasePath)

			round, err := storage.LoadCurrentRound()
			if err != nil {
				fmt.Println("No active round")
				return nil
			}

			fmt.Printf("Current Round: %s\n", round.ID)
			fmt.Printf("Status: %s\n", round.Status)
			fmt.Printf("Started: %s\n", round.StartedAt.Format("2006-01-02 15:04:05"))
			
			duration := time.Since(round.StartedAt)
			fmt.Printf("Duration: %s\n", formatDuration(duration))
			fmt.Printf("Events: %d\n", len(round.Events))

			return nil
		},
	}

	return cmd
}

func newRoundStatsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stats",
		Short: "Show current round statistics",
		Long:  `Show player statistics for the current round including points and task counts.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			databasePath, _ := cmd.Parent().Flags().GetString("database")
			storage := getStorage(databasePath)

			round, err := storage.LoadCurrentRound()
			if err != nil {
				fmt.Println("No active round")
				return nil
			}

			playerStats := make(map[string]int)
			playerTasks := make(map[string]int)

			for _, event := range round.Events {
				if event.Type == domain.EventScore || event.Type == domain.EventBonus {
					playerStats[event.Player] += event.Points
					if event.Type == domain.EventScore {
						playerTasks[event.Player]++
					}
				}
			}

			fmt.Printf("Round %s Statistics:\n", round.ID)
			fmt.Printf("%-15s %-8s %-8s\n", "Player", "Points", "Tasks")
			fmt.Printf("%-15s %-8s %-8s\n", "---------------", "--------", "--------")

			for player, points := range playerStats {
				tasks := playerTasks[player]
				fmt.Printf("%-15s %-8d %-8d\n", player, points, tasks)
			}

			return nil
		},
	}

	return cmd
}

func newRoundListCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all rounds",
		Long:  `List all historical rounds and the current active round if any.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			databasePath, _ := cmd.Parent().Flags().GetString("database")
			storage := getStorage(databasePath)

			roundIDs, err := storage.ListRounds()
			if err != nil {
				return fmt.Errorf("error listing rounds: %s", err.Error())
			}

			if len(roundIDs) == 0 {
				fmt.Println("No completed rounds found")
				return nil
			}

			fmt.Printf("Completed Rounds:\n")
			fmt.Printf("%-12s %-20s %-20s %-8s\n", "Round ID", "Started", "Closed", "Events")
			fmt.Printf("%-12s %-20s %-20s %-8s\n", "------------", "--------------------", "--------------------", "--------")

			for _, roundID := range roundIDs {
				round, err := storage.LoadRound(roundID)
				if err != nil {
					fmt.Printf("Error loading round %s: %s\n", roundID, err.Error())
					continue
				}

				startedAt := round.StartedAt.Format("2006-01-02 15:04:05")
				closedAt := "N/A"
				if round.ClosedAt != nil {
					closedAt = round.ClosedAt.Format("2006-01-02 15:04:05")
				}

				fmt.Printf("%-12s %-20s %-20s %-8d\n", round.ID, startedAt, closedAt, len(round.Events))
			}

			currentRound, err := storage.LoadCurrentRound()
			if err == nil {
				startedAt := currentRound.StartedAt.Format("2006-01-02 15:04:05")
				fmt.Printf("%-12s %-20s %-20s %-8d (ACTIVE)\n", currentRound.ID, startedAt, "N/A", len(currentRound.Events))
			}

			return nil
		},
	}

	return cmd
}

func formatDuration(d time.Duration) string {
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	return fmt.Sprintf("%dh %dm", hours, minutes)
}