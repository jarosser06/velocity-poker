package main

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"velocity-poker/internal/commands"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "vp",
		Short: "Velocity Poker - A gamified development productivity tool",
		Long: `Velocity Poker is a command-line tool that gamifies software development
by implementing a scoring system based on task estimation and completion.`,
	}

	// Global flags
	rootCmd.PersistentFlags().String("database", "", "Path to database directory (default: current directory)")
	
	// Bind the database flag to environment variable
	viper.BindPFlag("database", rootCmd.PersistentFlags().Lookup("database"))
	viper.BindEnv("database", "VELOCITY_POKER_DB")

	// Add all commands
	rootCmd.AddCommand(commands.NewInitCommand())
	rootCmd.AddCommand(commands.NewRulesCommand())
	rootCmd.AddCommand(commands.NewRoundCommand())
	rootCmd.AddCommand(commands.NewScoreCommand())
	rootCmd.AddCommand(commands.NewLeaderboardCommand())
	rootCmd.AddCommand(commands.NewStatsCommand())
	rootCmd.AddCommand(commands.NewLogsCommand())

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}