package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

// Execute is the cobra entry point invoked from main.
func Execute() error {
	rootCmd.AddCommand(serveCmd, migrateCmd, seedCmd)
	return rootCmd.Execute()
}

var rootCmd = &cobra.Command{
	Use:   "org-chart",
	Short: "Dataon organization chart service",
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("peringatan: gagal memuat .env: %v", err)
		}
	},
}

func main() {
	if err := Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
