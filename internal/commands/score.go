package commands

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"velocity-poker/internal/domain"
	"velocity-poker/internal/storage"
)

func NewScoreCommand() *cobra.Command {
	var blocksBid, blocksActual int
	var size, bonus string

	cmd := &cobra.Command{
		Use:   "score <@username>",
		Short: "Score tasks and bonuses for players",
		Long: `Score a task or add a bonus for a player.

For task scoring, provide --blocks-bid, --blocks-actual, and --size flags.
For bonus scoring, provide --bonus flag.

Examples:
  vp score @alice --blocks-bid 2 --blocks-actual 2 --size M
  vp score @bob --blocks-bid 1 --blocks-actual 3 --size XL
  vp score @charlie --bonus autonomous_automation`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			username := args[0]
			if !validateUsername(username) {
				return fmt.Errorf("username must start with @ (got '%s')", username)
			}

			cleanedUsername := cleanUsername(username)

			databasePath, _ := cmd.Flags().GetString("database")
			storage := getStorage(databasePath)

			config, err := storage.LoadConfig()
			if err != nil {
				return fmt.Errorf("error loading config: %s\nHint: Run 'vp init' first to initialize the game", err.Error())
			}

			round, err := storage.LoadCurrentRound()
			if err != nil {
				return fmt.Errorf("no active round found. Start a round first with 'vp round start'")
			}

			calculator := domain.NewScoreCalculator(config)

			if bonus != "" {
				return scoreBonusCommand(storage, &round, cleanedUsername, bonus, calculator)
			}

			return scoreTaskCommand(storage, &round, cleanedUsername, blocksBid, blocksActual, size, calculator)
		},
	}

	cmd.Flags().IntVar(&blocksBid, "blocks-bid", 0, "Number of blocks bid for the task")
	cmd.Flags().IntVar(&blocksActual, "blocks-actual", 0, "Number of blocks actually used")
	cmd.Flags().StringVar(&size, "size", "", "T-shirt size (S, M, L, XL, XXL)")
	cmd.Flags().StringVar(&bonus, "bonus", "", "Bonus type (autonomous_automation, human_in_loop)")

	return cmd
}

func scoreTaskCommand(stor *storage.Storage, round *domain.Round, username string, blocksBid, blocksActual int, sizeStr string, calculator *domain.ScoreCalculator) error {
	if blocksBid <= 0 || blocksActual <= 0 || sizeStr == "" {
		return fmt.Errorf("for task scoring, must provide --blocks-bid, --blocks-actual, and --size")
	}

	size := domain.TShirtSize(sizeStr)
	if !size.Valid() {
		return fmt.Errorf("invalid size '%s'. Must be one of: S, M, L, XL, XXL", sizeStr)
	}

	result := calculator.CalculateTaskScore(size, blocksBid, blocksActual)

	event := domain.RoundEvent{
		Timestamp:    time.Now(),
		Type:         domain.EventScore,
		Player:       username,
		BlocksBid:    &blocksBid,
		BlocksActual: &blocksActual,
		Size:         &size,
		Points:       result.Points,
		Status:       (*string)(&result.Status),
	}

	round.Events = append(round.Events, event)

	if err := stor.SaveCurrentRound(*round); err != nil {
		return fmt.Errorf("error saving round: %s", err.Error())
	}

	fmt.Printf("Task scored for %s:\n", username)
	fmt.Printf("  Size: %s (%d base points)\n", size, size.Points())
	fmt.Printf("  Blocks: %d bid / %d actual\n", blocksBid, blocksActual)
	fmt.Printf("  Status: %s\n", result.Status)
	fmt.Printf("  Points Earned: %d\n", result.Points)

	return nil
}

func scoreBonusCommand(stor *storage.Storage, round *domain.Round, username string, bonusStr string, calculator *domain.ScoreCalculator) error {
	bonusType := domain.BonusType(bonusStr)
	if !bonusType.Valid() {
		return fmt.Errorf("invalid bonus type '%s'. Must be one of: autonomous_automation, human_in_loop", bonusStr)
	}

	points := calculator.CalculateBonusScore(bonusType)

	event := domain.RoundEvent{
		Timestamp: time.Now(),
		Type:      domain.EventBonus,
		Player:    username,
		Points:    points,
		BonusType: &bonusType,
	}

	round.Events = append(round.Events, event)

	if err := stor.SaveCurrentRound(*round); err != nil {
		return fmt.Errorf("error saving round: %s", err.Error())
	}

	fmt.Printf("Bonus awarded to %s:\n", username)
	fmt.Printf("  Type: %s\n", bonusType)
	fmt.Printf("  Points Earned: %d\n", points)

	return nil
}