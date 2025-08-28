package commands

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"
	"velocity-poker/internal/domain"
	"velocity-poker/internal/storage"
)

func NewLeaderboardCommand() *cobra.Command {
	var roundID string

	cmd := &cobra.Command{
		Use:   "leaderboard",
		Short: "Display player leaderboards",
		Long: `Display current round and overall game standings.

If no --round flag is provided, shows both current round and overall standings.
Use --round to show leaderboard for a specific round.

Examples:
  vp leaderboard                    # Current + overall standings
  vp leaderboard --round 2024-01-15 # Specific round results`,
		RunE: func(cmd *cobra.Command, args []string) error {
			databasePath, _ := cmd.Flags().GetString("database")
			storage := getStorage(databasePath)

			if roundID != "" {
				return showRoundLeaderboard(storage, roundID)
			}

			return showCurrentAndOverallLeaderboard(storage)
		},
	}

	cmd.Flags().StringVar(&roundID, "round", "", "Show leaderboard for specific round (format: 2024-01-15)")

	return cmd
}

func showRoundLeaderboard(stor *storage.Storage, roundID string) error {
	round, err := stor.LoadRound(roundID)
	if err != nil {
		return fmt.Errorf("error loading round %s: %s", roundID, err.Error())
	}

	playerStats := make(map[string]*PlayerRoundStats)

	for _, event := range round.Events {
		if event.Type == domain.EventScore || event.Type == domain.EventBonus {
			username := event.Player
			if playerStats[username] == nil {
				playerStats[username] = &PlayerRoundStats{Username: username}
			}

			playerStats[username].Points += event.Points

			if event.Type == domain.EventScore {
				playerStats[username].Tasks++
				if event.BlocksBid != nil && event.BlocksActual != nil {
					playerStats[username].TotalBid += *event.BlocksBid
					playerStats[username].TotalActual += *event.BlocksActual

					if event.Status != nil && (*event.Status == string(domain.StatusHit) || *event.Status == string(domain.StatusBeat)) {
						playerStats[username].Hits++
					}
				}
			}
		}
	}

	var players []PlayerRoundStats
	for _, stats := range playerStats {
		if stats.Tasks > 0 {
			stats.HitRate = float64(stats.Hits) / float64(stats.Tasks) * 100
		}
		players = append(players, *stats)
	}

	sort.Slice(players, func(i, j int) bool {
		return players[i].Points > players[j].Points
	})

	fmt.Printf("Round %s Leaderboard:\n", roundID)
	fmt.Printf("%-5s %-15s %-8s %-8s %-12s %-10s\n", "Rank", "Player", "Points", "Tasks", "Bid/Actual", "Hit Rate")
	fmt.Printf("%-5s %-15s %-8s %-8s %-12s %-10s\n", "-----", "---------------", "--------", "--------", "------------", "----------")

	for i, player := range players {
		rank := i + 1
		points := fmt.Sprintf("%.1f", float64(player.Points))
		bidActual := fmt.Sprintf("%d/%d", player.TotalBid, player.TotalActual)
		hitRate := fmt.Sprintf("%.1f%%", player.HitRate)
		fmt.Printf("%-5d %-15s %-8s %-8d %-12s %-10s\n", rank, player.Username, points, player.Tasks, bidActual, hitRate)
	}

	return nil
}

func showCurrentAndOverallLeaderboard(stor *storage.Storage) error {
	currentRound, err := stor.LoadCurrentRound()
	hasCurrentRound := err == nil

	if hasCurrentRound {
		fmt.Printf("Current Round (%s):\n", currentRound.ID)
		showRoundStats(currentRound.Events)
		fmt.Println()
	}

	roundIDs, err := stor.ListRounds()
	if err != nil {
		return fmt.Errorf("error listing rounds: %s", err.Error())
	}

	allPlayerStats := make(map[string]*PlayerOverallStats)

	for _, roundID := range roundIDs {
		round, err := stor.LoadRound(roundID)
		if err != nil {
			fmt.Printf("Warning: Error loading round %s: %s\n", roundID, err.Error())
			continue
		}

		processRoundForOverallStats(round.Events, allPlayerStats)
	}

	if hasCurrentRound {
		processRoundForOverallStats(currentRound.Events, allPlayerStats)
	}

	var overallPlayers []PlayerOverallStats
	for _, stats := range allPlayerStats {
		if stats.Tasks > 0 {
			stats.AveragePoints = float64(stats.TotalPoints) / float64(stats.Rounds)
			stats.HitRate = float64(stats.Hits) / float64(stats.Tasks) * 100
		}
		overallPlayers = append(overallPlayers, *stats)
	}

	sort.Slice(overallPlayers, func(i, j int) bool {
		return overallPlayers[i].TotalPoints > overallPlayers[j].TotalPoints
	})

	fmt.Printf("Overall Game Standings:\n")
	fmt.Printf("%-5s %-15s %-12s %-8s %-12s %-12s\n", "Rank", "Player", "Total Points", "Rounds", "Avg Points", "Hit Rate")
	fmt.Printf("%-5s %-15s %-12s %-8s %-12s %-12s\n", "-----", "---------------", "------------", "--------", "------------", "------------")

	for i, player := range overallPlayers {
		rank := i + 1
		totalPoints := fmt.Sprintf("%.1f", float64(player.TotalPoints))
		avgPoints := fmt.Sprintf("%.1f", player.AveragePoints)
		hitRate := fmt.Sprintf("%.1f%%", player.HitRate)
		fmt.Printf("%-5d %-15s %-12s %-8d %-12s %-12s\n", rank, player.Username, totalPoints, player.Rounds, avgPoints, hitRate)
	}

	return nil
}

func showRoundStats(events []domain.RoundEvent) {
	playerStats := make(map[string]*PlayerRoundStats)

	for _, event := range events {
		if event.Type == domain.EventScore || event.Type == domain.EventBonus {
			username := event.Player
			if playerStats[username] == nil {
				playerStats[username] = &PlayerRoundStats{Username: username}
			}

			playerStats[username].Points += event.Points

			if event.Type == domain.EventScore {
				playerStats[username].Tasks++
				if event.BlocksBid != nil && event.BlocksActual != nil {
					playerStats[username].TotalBid += *event.BlocksBid
					playerStats[username].TotalActual += *event.BlocksActual

					if event.Status != nil && (*event.Status == string(domain.StatusHit) || *event.Status == string(domain.StatusBeat)) {
						playerStats[username].Hits++
					}
				}
			}
		}
	}

	var players []PlayerRoundStats
	for _, stats := range playerStats {
		if stats.Tasks > 0 {
			stats.HitRate = float64(stats.Hits) / float64(stats.Tasks) * 100
		}
		players = append(players, *stats)
	}

	sort.Slice(players, func(i, j int) bool {
		return players[i].Points > players[j].Points
	})

	fmt.Printf("%-5s %-15s %-8s %-8s %-12s %-10s\n", "Rank", "Player", "Points", "Tasks", "Bid/Actual", "Hit Rate")
	fmt.Printf("%-5s %-15s %-8s %-8s %-12s %-10s\n", "-----", "---------------", "--------", "--------", "------------", "----------")

	for i, player := range players {
		rank := i + 1
		points := fmt.Sprintf("%.1f", float64(player.Points))
		bidActual := fmt.Sprintf("%d/%d", player.TotalBid, player.TotalActual)
		hitRate := fmt.Sprintf("%.1f%%", player.HitRate)
		fmt.Printf("%-5d %-15s %-8s %-8d %-12s %-10s\n", rank, player.Username, points, player.Tasks, bidActual, hitRate)
	}
}

func processRoundForOverallStats(events []domain.RoundEvent, allPlayerStats map[string]*PlayerOverallStats) {
	roundPlayerStats := make(map[string]bool)

	for _, event := range events {
		if event.Type == domain.EventScore || event.Type == domain.EventBonus {
			username := event.Player
			if allPlayerStats[username] == nil {
				allPlayerStats[username] = &PlayerOverallStats{Username: username}
			}

			allPlayerStats[username].TotalPoints += event.Points

			if !roundPlayerStats[username] {
				allPlayerStats[username].Rounds++
				roundPlayerStats[username] = true
			}

			if event.Type == domain.EventScore {
				allPlayerStats[username].Tasks++

				if event.Status != nil && (*event.Status == string(domain.StatusHit) || *event.Status == string(domain.StatusBeat)) {
					allPlayerStats[username].Hits++
				}
			}
		}
	}
}


type PlayerRoundStats struct {
	Username    string
	Points      int
	Tasks       int
	Hits        int
	TotalBid    int
	TotalActual int
	HitRate     float64
}

type PlayerOverallStats struct {
	Username      string
	TotalPoints   int
	Rounds        int
	Tasks         int
	Hits          int
	AveragePoints float64
	HitRate       float64
}