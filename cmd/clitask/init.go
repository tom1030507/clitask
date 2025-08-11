package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/clitask/clitask/internal/config"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize clitask configuration and data directory",
	Long:  `Creates the necessary directories and configuration files for clitask.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.Get()
		
		// Create data directory
		if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
			return fmt.Errorf("failed to create data directory: %w", err)
		}
		fmt.Printf("✓ Created data directory: %s\n", cfg.DataDir)

		// Create empty JSON files
		todosFile := filepath.Join(cfg.DataDir, "todos.json")
		if _, err := os.Stat(todosFile); os.IsNotExist(err) {
			if err := os.WriteFile(todosFile, []byte("[]"), 0644); err != nil {
				return fmt.Errorf("failed to create todos file: %w", err)
			}
			fmt.Printf("✓ Created todos file: %s\n", todosFile)
		}

		habitsFile := filepath.Join(cfg.DataDir, "habits.json")
		if _, err := os.Stat(habitsFile); os.IsNotExist(err) {
			if err := os.WriteFile(habitsFile, []byte("[]"), 0644); err != nil {
				return fmt.Errorf("failed to create habits file: %w", err)
			}
			fmt.Printf("✓ Created habits file: %s\n", habitsFile)
		}

		// Save default config
		if err := config.SaveConfig(); err != nil {
			fmt.Printf("⚠ Could not save config file: %v\n", err)
		} else {
			homeDir, _ := os.UserHomeDir()
			configFile := filepath.Join(homeDir, ".clitask.yaml")
			fmt.Printf("✓ Created config file: %s\n", configFile)
		}

		fmt.Println("\n✨ Initialization complete! You can now start using clitask.")
		fmt.Println("\nExample commands:")
		fmt.Println("  clitask todo add \"Your first task\"")
		fmt.Println("  clitask habit add \"Daily exercise\"")
		fmt.Println("  clitask todo list")
		fmt.Println("  clitask habit list")
		
		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
