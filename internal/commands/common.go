package commands

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
	"velocity-poker/internal/storage"
)

func getStoragePath(databaseFlag string) string {
	// First check the flag parameter
	if databaseFlag != "" {
		return databaseFlag
	}

	// Then check viper (which includes environment variable)
	if dbPath := viper.GetString("database"); dbPath != "" {
		return dbPath
	}

	// Default to current working directory
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting current directory: %s\n", err.Error())
		os.Exit(1)
	}

	return wd
}

func getStorage(databaseFlag string) *storage.Storage {
	path := getStoragePath(databaseFlag)
	return storage.NewStorage(path)
}

func validateUsername(username string) bool {
	return len(username) > 0 && username[0] == '@'
}

func cleanUsername(username string) string {
	if len(username) > 0 && username[0] == '@' {
		return username[1:]
	}
	return username
}