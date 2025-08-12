package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/clitask/clitask/internal/config"
	"github.com/clitask/clitask/internal/export"
	"github.com/clitask/clitask/internal/storage"
	"github.com/clitask/clitask/internal/todo"
	"github.com/clitask/clitask/internal/ui"
	"github.com/spf13/cobra"
)

var todoCmd = &cobra.Command{
	Use:   "todo",
	Short: "Manage todo items",
	Long:  `Add, list, update, complete, and delete todo items.`,
}

var todoAddCmd = &cobra.Command{
	Use:   "add [text]",
	Short: "Add a new todo",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.Get()
		store, err := storage.NewJSONStorage(cfg.DataDir)
		if err != nil {
			return err
		}
		defer store.Close()

		service := todo.NewService(store)

		// Parse flags
		tags, _ := cmd.Flags().GetStringSlice("tag")
		priority, _ := cmd.Flags().GetInt("priority")
		dueStr, _ := cmd.Flags().GetString("due")

		var dueDate *time.Time
		if dueStr != "" {
			parsed, err := time.Parse("2006-01-02", dueStr)
			if err != nil {
				return fmt.Errorf("invalid due date format (use YYYY-MM-DD): %w", err)
			}
			dueDate = &parsed
		}

		t, err := service.Add(args[0], tags, priority, dueDate)
		if err != nil {
			return err
		}

		quiet, _ := cmd.Flags().GetBool("quiet")
		if !quiet {
			fmt.Printf("✓ Added todo #%d: %s\n", t.ID, t.Text)
		}
		return nil
	},
}

var todoListCmd = &cobra.Command{
	Use:   "list",
	Short: "List todos",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.Get()
		store, err := storage.NewJSONStorage(cfg.DataDir)
		if err != nil {
			return err
		}
		defer store.Close()

		service := todo.NewService(store)

		// Parse filters
		filters := todo.ListFilters{}
		
		all, _ := cmd.Flags().GetBool("all")
		done, _ := cmd.Flags().GetBool("done")
		pending, _ := cmd.Flags().GetBool("pending")
		
		if all {
			filters.Status = "all"
		} else if done {
			filters.Status = "done"
		} else if pending || (!all && !done) {
			filters.Status = "pending"
		}

		tags, _ := cmd.Flags().GetStringSlice("tag")
		filters.Tags = tags

		beforeStr, _ := cmd.Flags().GetString("before")
		if beforeStr != "" {
			parsed, err := time.Parse("2006-01-02", beforeStr)
			if err != nil {
				return fmt.Errorf("invalid before date format: %w", err)
			}
			filters.Before = &parsed
		}

		afterStr, _ := cmd.Flags().GetString("after")
		if afterStr != "" {
			parsed, err := time.Parse("2006-01-02", afterStr)
			if err != nil {
				return fmt.Errorf("invalid after date format: %w", err)
			}
			filters.After = &parsed
		}

		todos, err := service.List(filters)
		if err != nil {
			return err
		}

		json, _ := cmd.Flags().GetBool("json")
		format := cfg.Output
		if json {
			format = "json"
		}

		return ui.PrintTodos(todos, format, cfg.NoColor)
	},
}

var todoUpdateCmd = &cobra.Command{
	Use:   "update [id]",
	Short: "Update a todo",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.ParseUint(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid todo ID: %w", err)
		}

		cfg := config.Get()
		store, err := storage.NewJSONStorage(cfg.DataDir)
		if err != nil {
			return err
		}
		defer store.Close()

		service := todo.NewService(store)

		updates := todo.UpdateOptions{}

		text, _ := cmd.Flags().GetString("text")
		if text != "" {
			updates.Text = &text
		}

		priority, _ := cmd.Flags().GetInt("priority")
		if cmd.Flags().Changed("priority") {
			updates.Priority = &priority
		}

		dueStr, _ := cmd.Flags().GetString("due")
		if dueStr != "" {
			if dueStr == "none" {
				updates.ClearDue = true
			} else {
				parsed, err := time.Parse("2006-01-02", dueStr)
				if err != nil {
					return fmt.Errorf("invalid due date format: %w", err)
				}
				updates.DueAt = &parsed
			}
		}

		tagStr, _ := cmd.Flags().GetString("tag")
		if tagStr != "" {
			parts := strings.Split(tagStr, ",")
			for _, part := range parts {
				part = strings.TrimSpace(part)
				if strings.HasPrefix(part, "add:") {
					updates.AddTags = append(updates.AddTags, strings.TrimPrefix(part, "add:"))
				} else if strings.HasPrefix(part, "del:") {
					updates.RemoveTags = append(updates.RemoveTags, strings.TrimPrefix(part, "del:"))
				}
			}
		}

		if err := service.Update(id, updates); err != nil {
			return err
		}

		quiet, _ := cmd.Flags().GetBool("quiet")
		if !quiet {
			fmt.Printf("✓ Updated todo #%d\n", id)
		}
		return nil
	},
}

var todoDoneCmd = &cobra.Command{
	Use:   "done [id]",
	Short: "Mark a todo as done",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.ParseUint(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid todo ID: %w", err)
		}

		cfg := config.Get()
		store, err := storage.NewJSONStorage(cfg.DataDir)
		if err != nil {
			return err
		}
		defer store.Close()

		service := todo.NewService(store)

		if err := service.Complete(id); err != nil {
			return err
		}

		quiet, _ := cmd.Flags().GetBool("quiet")
		if !quiet {
			fmt.Printf("✓ Marked todo #%d as done\n", id)
		}
		return nil
	},
}

var todoUndoneCmd = &cobra.Command{
	Use:   "undone [id]",
	Short: "Mark a todo as not done",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.ParseUint(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid todo ID: %w", err)
		}

		cfg := config.Get()
		store, err := storage.NewJSONStorage(cfg.DataDir)
		if err != nil {
			return err
		}
		defer store.Close()

		service := todo.NewService(store)

		if err := service.Uncomplete(id); err != nil {
			return err
		}

		quiet, _ := cmd.Flags().GetBool("quiet")
		if !quiet {
			fmt.Printf("✓ Marked todo #%d as not done\n", id)
		}
		return nil
	},
}

var todoDeleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete a todo",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.ParseUint(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid todo ID: %w", err)
		}

		force, _ := cmd.Flags().GetBool("force")
		if !force {
			fmt.Printf("Are you sure you want to delete todo #%d? (y/N): ", id)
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

		service := todo.NewService(store)

		if err := service.Delete(id); err != nil {
			return err
		}

		quiet, _ := cmd.Flags().GetBool("quiet")
		if !quiet {
			fmt.Printf("✓ Deleted todo #%d\n", id)
		}
		return nil
	},
}

var todoExportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export todos to file",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.Get()
		store, err := storage.NewJSONStorage(cfg.DataDir)
		if err != nil {
			return err
		}
		defer store.Close()

		service := todo.NewService(store)

		// Get all todos
		todos, err := service.List(todo.ListFilters{})
		if err != nil {
			return err
		}

		format, _ := cmd.Flags().GetString("format")
		output, _ := cmd.Flags().GetString("out")

		if output == "" {
			output = fmt.Sprintf("todos_%s.%s", time.Now().Format("20060102_150405"), format)
		}

		exporter := export.NewTodoExporter(todos)
		
		switch format {
		case "json":
			err = exporter.ExportJSON(output)
		case "csv":
			err = exporter.ExportCSV(output)
		default:
			return fmt.Errorf("unsupported format: %s", format)
		}

		if err != nil {
			return err
		}

		quiet, _ := cmd.Flags().GetBool("quiet")
		if !quiet {
			fmt.Printf("✓ Exported %d todos to %s\n", len(todos), output)
		}
		return nil
	},
}

var todoClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear todos based on filters",
	RunE: func(cmd *cobra.Command, args []string) error {
		done, _ := cmd.Flags().GetBool("done")
		beforeStr, _ := cmd.Flags().GetString("before")

		if !done && beforeStr == "" {
			return fmt.Errorf("specify --done or --before filter")
		}

		var before *time.Time
		if beforeStr != "" {
			parsed, err := time.Parse("2006-01-02", beforeStr)
			if err != nil {
				return fmt.Errorf("invalid before date format: %w", err)
			}
			before = &parsed
		}

		cfg := config.Get()
		store, err := storage.NewJSONStorage(cfg.DataDir)
		if err != nil {
			return err
		}
		defer store.Close()

		service := todo.NewService(store)

		count, err := service.Clear(done, before)
		if err != nil {
			return err
		}

		quiet, _ := cmd.Flags().GetBool("quiet")
		if !quiet {
			fmt.Printf("✓ Cleared %d todos\n", count)
		}
		return nil
	},
}

func init() {
	// Add subcommands
	todoCmd.AddCommand(todoAddCmd)
	todoCmd.AddCommand(todoListCmd)
	todoCmd.AddCommand(todoUpdateCmd)
	todoCmd.AddCommand(todoDoneCmd)
	todoCmd.AddCommand(todoUndoneCmd)
	todoCmd.AddCommand(todoDeleteCmd)
	todoCmd.AddCommand(todoClearCmd)
	todoCmd.AddCommand(todoExportCmd)

	// Add command flags
	todoAddCmd.Flags().StringSlice("tag", nil, "tags (comma-separated)")
	todoAddCmd.Flags().Int("priority", 3, "priority (1-5)")
	todoAddCmd.Flags().String("due", "", "due date (YYYY-MM-DD)")

	todoListCmd.Flags().Bool("all", false, "show all todos")
	todoListCmd.Flags().Bool("done", false, "show only done todos")
	todoListCmd.Flags().Bool("pending", false, "show only pending todos")
	todoListCmd.Flags().StringSlice("tag", nil, "filter by tags")
	todoListCmd.Flags().String("before", "", "filter by created before date")
	todoListCmd.Flags().String("after", "", "filter by created after date")
	todoListCmd.Flags().Bool("json", false, "output as JSON")

	todoUpdateCmd.Flags().String("text", "", "new text")
	todoUpdateCmd.Flags().Int("priority", 0, "new priority")
	todoUpdateCmd.Flags().String("due", "", "new due date (YYYY-MM-DD or 'none' to clear)")
	todoUpdateCmd.Flags().String("tag", "", "modify tags (add:tag1,del:tag2)")

	todoDeleteCmd.Flags().Bool("force", false, "skip confirmation")

	todoClearCmd.Flags().Bool("done", false, "clear done todos")
	todoClearCmd.Flags().String("before", "", "clear todos created before date")

	todoExportCmd.Flags().String("format", "csv", "export format (csv or json)")
	todoExportCmd.Flags().String("out", "", "output filename")

	rootCmd.AddCommand(todoCmd)
}
