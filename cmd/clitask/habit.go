package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/clitask/clitask/internal/config"
	"github.com/clitask/clitask/internal/export"
	"github.com/clitask/clitask/internal/habit"
	"github.com/clitask/clitask/internal/storage"
	"github.com/clitask/clitask/internal/ui"
	"github.com/spf13/cobra"
)

var habitCmd = &cobra.Command{
	Use:   "habit",
	Short: "Manage habits",
	Long:  `Add, list, check, and track your daily habits.`,
}

var habitAddCmd = &cobra.Command{
	Use:   "add [name]",
	Short: "Add a new habit",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.Get()
		store, err := storage.NewJSONStorage(cfg.DataDir)
		if err != nil {
			return err
		}
		defer store.Close()

		service := habit.NewService(store)

		// Parse flags
		desc, _ := cmd.Flags().GetString("desc")
		tags, _ := cmd.Flags().GetStringSlice("tags")
		targetStr, _ := cmd.Flags().GetString("target")

		// Parse target
		target := habit.Target{Period: habit.Daily, Count: 1}
		if targetStr != "" {
			parts := strings.Split(targetStr, "/")
			if len(parts) != 2 {
				return fmt.Errorf("invalid target format (use N/period, e.g., 5/w)")
			}
			
			count, err := strconv.Atoi(parts[0])
			if err != nil {
				return fmt.Errorf("invalid target count: %w", err)
			}
			target.Count = count

			switch strings.ToLower(parts[1]) {
			case "d", "day", "daily":
				target.Period = habit.Daily
			case "w", "week", "weekly":
				target.Period = habit.Weekly
			case "m", "month", "monthly":
				target.Period = habit.Monthly
			default:
				return fmt.Errorf("invalid target period (use d/w/m)")
			}
		}

		h, err := service.Add(args[0], desc, target, tags)
		if err != nil {
			return err
		}

		quiet, _ := cmd.Flags().GetBool("quiet")
		if !quiet {
			fmt.Printf("✓ Added habit #%d: %s (Target: %d/%s)\n", 
				h.ID, h.Name, h.Target.Count, h.Target.Period)
		}
		return nil
	},
}

var habitListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all habits",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.Get()
		store, err := storage.NewJSONStorage(cfg.DataDir)
		if err != nil {
			return err
		}
		defer store.Close()

		service := habit.NewService(store)

		habits, err := service.List()
		if err != nil {
			return err
		}

		json, _ := cmd.Flags().GetBool("json")
		format := cfg.Output
		if json {
			format = "json"
		}

		return ui.PrintHabits(habits, format, cfg.NoColor)
	},
}

var habitCheckCmd = &cobra.Command{
	Use:   "check [name or id]",
	Short: "Mark a habit as done",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.Get()
		store, err := storage.NewJSONStorage(cfg.DataDir)
		if err != nil {
			return err
		}
		defer store.Close()

		service := habit.NewService(store)

		// Parse date
		dateStr, _ := cmd.Flags().GetString("date")
		date := time.Now()
		if dateStr != "" {
			parsed, err := time.Parse("2006-01-02", dateStr)
			if err != nil {
				return fmt.Errorf("invalid date format: %w", err)
			}
			date = parsed
		}

		// Parse count
		count, _ := cmd.Flags().GetInt("count")
		if count <= 0 {
			count = 1
		}

		// Try to parse as ID first
		if id, err := strconv.ParseUint(args[0], 10, 64); err == nil {
			err = service.Check(id, date, count)
		} else {
			// Otherwise treat as name
			err = service.CheckByName(args[0], date, count)
		}

		if err != nil {
			return err
		}

		quiet, _ := cmd.Flags().GetBool("quiet")
		if !quiet {
			fmt.Printf("✓ Checked habit '%s' for %s (count: %d)\n", 
				args[0], date.Format("2006-01-02"), count)
		}
		return nil
	},
}

var habitUncheckCmd = &cobra.Command{
	Use:   "uncheck [name or id]",
	Short: "Unmark a habit completion",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.Get()
		store, err := storage.NewJSONStorage(cfg.DataDir)
		if err != nil {
			return err
		}
		defer store.Close()

		service := habit.NewService(store)

		// Parse date
		dateStr, _ := cmd.Flags().GetString("date")
		date := time.Now()
		if dateStr != "" {
			parsed, err := time.Parse("2006-01-02", dateStr)
			if err != nil {
				return fmt.Errorf("invalid date format: %w", err)
			}
			date = parsed
		}

		// Parse count
		count, _ := cmd.Flags().GetInt("count")
		if count <= 0 {
			count = 1
		}

		// Try to parse as ID first
		if id, err := strconv.ParseUint(args[0], 10, 64); err == nil {
			err = service.Uncheck(id, date, count)
		} else {
			// Otherwise treat as name
			err = service.UncheckByName(args[0], date, count)
		}

		if err != nil {
			return err
		}

		quiet, _ := cmd.Flags().GetBool("quiet")
		if !quiet {
			fmt.Printf("✓ Unchecked habit '%s' for %s (count: %d)\n", 
				args[0], date.Format("2006-01-02"), count)
		}
		return nil
	},
}

var habitStatsCmd = &cobra.Command{
	Use:   "stats [name or id]",
	Short: "Show habit statistics",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.Get()
		store, err := storage.NewJSONStorage(cfg.DataDir)
		if err != nil {
			return err
		}
		defer store.Close()

		service := habit.NewService(store)

		// Parse range
		rangeStr, _ := cmd.Flags().GetString("range")
		duration := 30 * 24 * time.Hour // Default 30 days

		if rangeStr != "" {
			// Parse range like "30d", "12w", "6m"
			if len(rangeStr) < 2 {
				return fmt.Errorf("invalid range format")
			}
			
			numStr := rangeStr[:len(rangeStr)-1]
			unit := rangeStr[len(rangeStr)-1:]
			
			num, err := strconv.Atoi(numStr)
			if err != nil {
				return fmt.Errorf("invalid range number: %w", err)
			}

			switch unit {
			case "d":
				duration = time.Duration(num) * 24 * time.Hour
			case "w":
				duration = time.Duration(num) * 7 * 24 * time.Hour
			case "m":
				duration = time.Duration(num) * 30 * 24 * time.Hour
			default:
				return fmt.Errorf("invalid range unit (use d/w/m)")
			}
		}

		var stats *habit.Stats
		// Try to parse as ID first
		if id, err := strconv.ParseUint(args[0], 10, 64); err == nil {
			stats, err = service.GetStats(id, duration)
		} else {
			// Otherwise treat as name
			stats, err = service.GetStatsByName(args[0], duration)
		}

		if err != nil {
			return err
		}

		showCalendar, _ := cmd.Flags().GetBool("calendar")
		json, _ := cmd.Flags().GetBool("json")
		format := cfg.Output
		if json {
			format = "json"
		}

		return ui.PrintHabitStats(stats, showCalendar, format, cfg.NoColor)
	},
}

var habitUpdateCmd = &cobra.Command{
	Use:   "update [id]",
	Short: "Update a habit",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.ParseUint(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid habit ID: %w", err)
		}

		cfg := config.Get()
		store, err := storage.NewJSONStorage(cfg.DataDir)
		if err != nil {
			return err
		}
		defer store.Close()

		service := habit.NewService(store)

		updates := habit.UpdateOptions{}

		name, _ := cmd.Flags().GetString("name")
		if name != "" {
			updates.Name = &name
		}

		desc, _ := cmd.Flags().GetString("desc")
		if desc != "" {
			updates.Description = &desc
		}

		targetStr, _ := cmd.Flags().GetString("target")
		if targetStr != "" {
			parts := strings.Split(targetStr, "/")
			if len(parts) != 2 {
				return fmt.Errorf("invalid target format")
			}
			
			count, err := strconv.Atoi(parts[0])
			if err != nil {
				return fmt.Errorf("invalid target count: %w", err)
			}

			target := habit.Target{Count: count}
			switch strings.ToLower(parts[1]) {
			case "d", "day", "daily":
				target.Period = habit.Daily
			case "w", "week", "weekly":
				target.Period = habit.Weekly
			case "m", "month", "monthly":
				target.Period = habit.Monthly
			default:
				return fmt.Errorf("invalid target period")
			}
			updates.Target = &target
		}

		tags, _ := cmd.Flags().GetStringSlice("tags")
		if cmd.Flags().Changed("tags") {
			updates.Tags = tags
		}

		if err := service.Update(id, updates); err != nil {
			return err
		}

		quiet, _ := cmd.Flags().GetBool("quiet")
		if !quiet {
			fmt.Printf("✓ Updated habit #%d\n", id)
		}
		return nil
	},
}

var habitExportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export habits to file",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.Get()
		store, err := storage.NewJSONStorage(cfg.DataDir)
		if err != nil {
			return err
		}
		defer store.Close()

		service := habit.NewService(store)

		// Get all habits
		habits, err := service.List()
		if err != nil {
			return err
		}

		format, _ := cmd.Flags().GetString("format")
		output, _ := cmd.Flags().GetString("out")
		stats, _ := cmd.Flags().GetBool("stats")

		if output == "" {
			if stats {
				output = fmt.Sprintf("habit_stats_%s.csv", time.Now().Format("20060102_150405"))
			} else {
				output = fmt.Sprintf("habits_%s.%s", time.Now().Format("20060102_150405"), format)
			}
		}

		exporter := export.NewHabitExporter(habits)
		
		if stats {
			// Export statistics
			rangeStr, _ := cmd.Flags().GetString("range")
			duration := 30 * 24 * time.Hour // Default 30 days
			
			if rangeStr != "" {
				if len(rangeStr) < 2 {
					return fmt.Errorf("invalid range format")
				}
				
				numStr := rangeStr[:len(rangeStr)-1]
				unit := rangeStr[len(rangeStr)-1:]
				
				num, err := strconv.Atoi(numStr)
				if err != nil {
					return fmt.Errorf("invalid range number: %w", err)
				}

				switch unit {
				case "d":
					duration = time.Duration(num) * 24 * time.Hour
				case "w":
					duration = time.Duration(num) * 7 * 24 * time.Hour
				case "m":
					duration = time.Duration(num) * 30 * 24 * time.Hour
				default:
					return fmt.Errorf("invalid range unit (use d/w/m)")
				}
			}
			
			err = exporter.ExportStatistics(output, duration)
		} else {
			// Export habits
			switch format {
			case "json":
				err = exporter.ExportJSON(output)
			case "csv":
				err = exporter.ExportCSV(output)
			default:
				return fmt.Errorf("unsupported format: %s", format)
			}
		}

		if err != nil {
			return err
		}

		quiet, _ := cmd.Flags().GetBool("quiet")
		if !quiet {
			if stats {
				fmt.Printf("✓ Exported statistics for %d habits to %s\n", len(habits), output)
			} else {
				fmt.Printf("✓ Exported %d habits to %s\n", len(habits), output)
			}
		}
		return nil
	},
}

var habitDeleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete a habit",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.ParseUint(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid habit ID: %w", err)
		}

		force, _ := cmd.Flags().GetBool("force")
		if !force {
			fmt.Printf("Are you sure you want to delete habit #%d? (y/N): ", id)
			var response string
			fmt.Scanln(&response)
			if strings.ToLower(response) != "y" {
				fmt.Println("Cancelled")
				return nil
			}
		}

		cfg := config.Get()
		store, err := storage.NewJSONStorage(cfg.DataDir)
		if err != nil {
			return err
		}
		defer store.Close()

		service := habit.NewService(store)

		if err := service.Delete(id); err != nil {
			return err
		}

		quiet, _ := cmd.Flags().GetBool("quiet")
		if !quiet {
			fmt.Printf("✓ Deleted habit #%d\n", id)
		}
		return nil
	},
}

func init() {
	// Add subcommands
	habitCmd.AddCommand(habitAddCmd)
	habitCmd.AddCommand(habitListCmd)
	habitCmd.AddCommand(habitCheckCmd)
	habitCmd.AddCommand(habitUncheckCmd)
	habitCmd.AddCommand(habitStatsCmd)
	habitCmd.AddCommand(habitUpdateCmd)
	habitCmd.AddCommand(habitDeleteCmd)
	habitCmd.AddCommand(habitExportCmd)

	// Add command flags
	habitAddCmd.Flags().String("desc", "", "habit description")
	habitAddCmd.Flags().StringSlice("tags", nil, "tags (comma-separated)")
	habitAddCmd.Flags().String("target", "1/d", "target (e.g., 5/w for 5 times per week)")

	habitListCmd.Flags().Bool("json", false, "output as JSON")

	habitCheckCmd.Flags().String("date", "", "date to check (YYYY-MM-DD, default: today)")
	habitCheckCmd.Flags().Int("count", 1, "completion count")

	habitUncheckCmd.Flags().String("date", "", "date to uncheck (YYYY-MM-DD, default: today)")
	habitUncheckCmd.Flags().Int("count", 1, "completion count to remove")

	habitStatsCmd.Flags().String("range", "30d", "time range (e.g., 30d, 12w, 6m)")
	habitStatsCmd.Flags().Bool("calendar", false, "show calendar view")
	habitStatsCmd.Flags().Bool("streaks", false, "show streak information")
	habitStatsCmd.Flags().Bool("json", false, "output as JSON")

	habitUpdateCmd.Flags().String("name", "", "new name")
	habitUpdateCmd.Flags().String("desc", "", "new description")
	habitUpdateCmd.Flags().String("target", "", "new target")
	habitUpdateCmd.Flags().StringSlice("tags", nil, "new tags")

	habitDeleteCmd.Flags().Bool("force", false, "skip confirmation")

	habitExportCmd.Flags().String("format", "csv", "export format (csv or json)")
	habitExportCmd.Flags().String("out", "", "output filename")
	habitExportCmd.Flags().Bool("stats", false, "export statistics instead of habits")
	habitExportCmd.Flags().String("range", "30d", "time range for statistics (e.g., 30d, 12w, 6m)")

	rootCmd.AddCommand(habitCmd)
}
