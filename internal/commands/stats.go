package commands

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"velocity-poker/internal/domain"
)

func NewStatsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stats",
		Short: "Statistics and analytics commands",
		Long: `Statistics and analytics commands for analyzing team performance and trends.

Available subcommands:
  player     Show detailed statistics for a specific player
  velocity   Show team velocity progression over time`,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Available subcommands: player, velocity")
			fmt.Println("Use 'vp stats <subcommand> --help' for more information about a command.")
		},
	}

	cmd.AddCommand(newPlayerStatsCommand())
	cmd.AddCommand(newVelocityCommand())

	return cmd
}

func newPlayerStatsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "player <@username>",
		Short: "Show detailed player statistics",
		Long: `Show detailed statistics for a specific player including points, rounds played, and efficiency metrics.

Example:
  vp stats player @alice`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			username := args[0]
			if !validateUsername(username) {
				return fmt.Errorf("username must start with @ (got '%s')", username)
			}

			cleanedUsername := cleanUsername(username)

			databasePath, _ := cmd.Parent().Parent().Flags().GetString("database")
			storage := getStorage(databasePath)

			roundIDs, err := storage.ListRounds()
			if err != nil {
				return fmt.Errorf("error listing rounds: %s", err.Error())
			}

			var allEvents []domain.RoundEvent
			var roundsPlayed int

			for _, roundID := range roundIDs {
				round, err := storage.LoadRound(roundID)
				if err != nil {
					fmt.Printf("Warning: Error loading round %s: %s\n", roundID, err.Error())
					continue
				}

				hasEvents := false
				for _, event := range round.Events {
					if event.Player == cleanedUsername {
						allEvents = append(allEvents, event)
						hasEvents = true
					}
				}
				if hasEvents {
					roundsPlayed++
				}
			}

			currentRound, err := storage.LoadCurrentRound()
			if err == nil {
				hasCurrentEvents := false
				for _, event := range currentRound.Events {
					if event.Player == cleanedUsername {
						allEvents = append(allEvents, event)
						hasCurrentEvents = true
					}
				}
				if hasCurrentEvents {
					roundsPlayed++
				}
			}

			if len(allEvents) == 0 {
				fmt.Printf("No statistics found for player %s\n", username)
				return nil
			}

			stats := domain.CalculatePlayerStats(allEvents)
			stats.Username = cleanedUsername
			stats.RoundsPlayed = roundsPlayed

			if stats.RoundsPlayed > 0 {
				stats.AveragePoints = float64(stats.TotalPoints) / float64(stats.RoundsPlayed)
			}

			fmt.Printf("Player Statistics for %s:\n", username)
			fmt.Printf("  Total Points: %d\n", stats.TotalPoints)
			fmt.Printf("  Rounds Played: %d\n", stats.RoundsPlayed)
			fmt.Printf("  Average Points per Round: %.1f\n", stats.AveragePoints)
			fmt.Printf("  Tasks Completed: %d\n", stats.TasksCompleted)
			fmt.Printf("  Hit Rate: %.1f%%\n", stats.HitRate)
			fmt.Printf("  Total Blocks Bid: %d\n", stats.TotalBlocksBid)
			fmt.Printf("  Total Blocks Used: %d\n", stats.TotalBlocksUsed)
			fmt.Printf("  Efficiency Ratio: %.2f\n", stats.EfficiencyRatio)

			return nil
		},
	}

	return cmd
}

func newVelocityCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "velocity",
		Short: "Show team velocity progression over time",
		Long:  `Show team velocity progression over time with visual charts and trend analysis.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			databasePath, _ := cmd.Parent().Parent().Flags().GetString("database")
			storage := getStorage(databasePath)

			roundIDs, err := storage.ListRounds()
			if err != nil {
				return fmt.Errorf("error listing rounds: %s", err.Error())
			}

			if len(roundIDs) == 0 {
				fmt.Println("No completed rounds found")
				return nil
			}

			var roundData []RoundVelocity
			for _, roundID := range roundIDs {
				round, err := storage.LoadRound(roundID)
				if err != nil {
					fmt.Printf("Warning: Error loading round %s: %s\n", roundID, err.Error())
					continue
				}

				totalPoints := 0
				for _, event := range round.Events {
					if event.Type == domain.EventScore || event.Type == domain.EventBonus {
						totalPoints += event.Points
					}
				}

				roundData = append(roundData, RoundVelocity{
					ID:          roundID,
					StartedAt:   round.StartedAt,
					TotalPoints: totalPoints,
				})
			}

			sort.Slice(roundData, func(i, j int) bool {
				return roundData[i].StartedAt.Before(roundData[j].StartedAt)
			})

			fmt.Printf("Team Velocity Chart:\n")
			fmt.Printf("%-12s %-20s %-12s %-15s\n", "Round", "Date", "Points", "Progress")
			fmt.Printf("%-12s %-20s %-12s %-15s\n", "------------", "--------------------", "------------", "---------------")

			maxPoints := 0
			for _, rd := range roundData {
				if rd.TotalPoints > maxPoints {
					maxPoints = rd.TotalPoints
				}
			}

			for _, rd := range roundData {
				date := rd.StartedAt.Format("2006-01-02 15:04:05")
				progress := generateProgressBar(rd.TotalPoints, maxPoints, 15)
				
				fmt.Printf("%-12s %-20s %-12d %s\n", rd.ID, date, rd.TotalPoints, progress)
			}

			if len(roundData) > 1 {
				fmt.Println()
				showVelocityTrends(roundData)
			}

			return nil
		},
	}

	return cmd
}

func generateProgressBar(points, maxPoints, width int) string {
	if maxPoints == 0 {
		return strings.Repeat(" ", width)
	}

	filled := int(float64(points) / float64(maxPoints) * float64(width))
	if filled > width {
		filled = width
	}

	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

func showVelocityTrends(roundData []RoundVelocity) {
	fmt.Printf("Velocity Trends:\n")

	if len(roundData) >= 2 {
		first := roundData[0]
		last := roundData[len(roundData)-1]
		
		totalGrowth := last.TotalPoints - first.TotalPoints
		percentGrowth := 0.0
		if first.TotalPoints > 0 {
			percentGrowth = float64(totalGrowth) / float64(first.TotalPoints) * 100
		}

		fmt.Printf("  Overall Growth: %d points (%.1f%%)\n", totalGrowth, percentGrowth)
	}

	if len(roundData) >= 3 {
		var recentGrowth []int
		for i := 1; i < len(roundData); i++ {
			growth := roundData[i].TotalPoints - roundData[i-1].TotalPoints
			recentGrowth = append(recentGrowth, growth)
		}

		sum := 0
		for _, growth := range recentGrowth {
			sum += growth
		}
		avgGrowth := float64(sum) / float64(len(recentGrowth))

		fmt.Printf("  Average Round-to-Round Growth: %.1f points\n", avgGrowth)
	}

	totalPoints := 0
	for _, rd := range roundData {
		totalPoints += rd.TotalPoints
	}
	avgPoints := float64(totalPoints) / float64(len(roundData))
	fmt.Printf("  Average Points per Round: %.1f\n", avgPoints)
}

type RoundVelocity struct {
	ID          string
	StartedAt   time.Time
	TotalPoints int
}