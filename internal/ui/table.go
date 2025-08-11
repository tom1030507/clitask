package ui

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/clitask/clitask/internal/habit"
	"github.com/clitask/clitask/internal/todo"
	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
)

// PrintTodos prints todos in table or JSON format
func PrintTodos(todos []todo.Todo, format string, noColor bool) error {
	if format == "json" {
		return printJSON(todos)
	}

	if len(todos) == 0 {
		fmt.Println("No todos found")
		return nil
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.Header("ID", "Text", "Status", "Priority", "Tags", "Due", "Created")

	for _, t := range todos {
		status := "[ ]"
		if t.Done {
			if noColor {
				status = "[✓]"
			} else {
				status = color.GreenString("[✓]")
			}
		}

		priority := strconv.Itoa(t.Priority)
		if !noColor {
			switch t.Priority {
			case 1:
				priority = color.RedString(priority)
			case 2:
				priority = color.YellowString(priority)
			case 3:
				priority = color.WhiteString(priority)
			case 4:
				priority = color.CyanString(priority)
			case 5:
				priority = color.BlueString(priority)
			}
		}

		tags := strings.Join(t.Tags, ", ")
		
		due := "-"
		if t.DueAt != nil {
			due = t.DueAt.Format("2006-01-02")
			if t.IsOverdue() && !noColor {
				due = color.RedString(due)
			}
		}

		created := t.CreatedAt.Format("2006-01-02")

		text := t.Text
		if len(text) > 50 {
			text = text[:47] + "..."
		}

		table.Append([]string{
			fmt.Sprintf("%d", t.ID),
			text,
			status,
			priority,
			tags,
			due,
			created,
		})
	}

	table.Render()
	fmt.Printf("\nTotal: %d todos\n", len(todos))
	
	return nil
}

// PrintHabits prints habits in table or JSON format
func PrintHabits(habits []habit.Habit, format string, noColor bool) error {
	if format == "json" {
		return printJSON(habits)
	}

	if len(habits) == 0 {
		fmt.Println("No habits found")
		return nil
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.Header("ID", "Name", "Target", "Streak", "Today", "Tags", "Created")

	today := time.Now()
	
	for _, h := range habits {
		targetStr := fmt.Sprintf("%d/%s", h.Target.Count, string(h.Target.Period[:1]))
		
		streakStr := fmt.Sprintf("%d", h.StreakCache.Current)
		if h.StreakCache.Current > 0 && !noColor {
			streakStr = color.GreenString(streakStr)
		}
		
		todayStatus := "[ ]"
		if h.IsCompletedForDate(today) {
			if noColor {
				todayStatus = "[✓]"
			} else {
				todayStatus = color.GreenString("[✓]")
			}
		}

		tags := strings.Join(h.Tags, ", ")
		created := h.CreatedAt.Format("2006-01-02")

		name := h.Name
		if len(name) > 30 {
			name = name[:27] + "..."
		}

		table.Append([]string{
			fmt.Sprintf("%d", h.ID),
			name,
			targetStr,
			streakStr,
			todayStatus,
			tags,
			created,
		})
	}

	table.Render()
	fmt.Printf("\nTotal: %d habits\n", len(habits))
	
	return nil
}

// PrintHabitStats prints habit statistics
func PrintHabitStats(stats *habit.Stats, showCalendar bool, format string, noColor bool) error {
	if format == "json" {
		return printJSON(stats)
	}

	fmt.Printf("\n=== %s Statistics ===\n", stats.HabitName)
	fmt.Printf("Current Streak: %d days\n", stats.CurrentStreak)
	fmt.Printf("Best Streak:    %d days\n", stats.BestStreak)
	fmt.Printf("Completion Rate: %.1f%%\n", stats.CompletionRate)

	if showCalendar {
		fmt.Println("\n=== Calendar View ===")
		printCalendar(stats.DailyLog, noColor)
	}

	return nil
}

func printCalendar(dailyLog map[string]int, noColor bool) {
	// Get the last 30 days
	today := time.Now()
	startDate := today.AddDate(0, 0, -29)

	fmt.Println("Last 30 days:")
	fmt.Println("Mo Tu We Th Fr Sa Su")

	// Align to Monday
	for startDate.Weekday() != time.Monday {
		startDate = startDate.AddDate(0, 0, -1)
	}

	// Print calendar
	for d := startDate; !d.After(today); d = d.AddDate(0, 0, 1) {
		if d.Before(today.AddDate(0, 0, -29)) {
			fmt.Print("   ")
		} else {
			dateStr := d.Format("2006-01-02")
			count := dailyLog[dateStr]
			
			symbol := " · "
			if count > 0 {
				if noColor {
					symbol = " ●"
				} else {
					symbol = color.GreenString(" ●")
				}
			}
			
			fmt.Print(symbol)
		}

		// New line on Sunday
		if d.Weekday() == time.Sunday {
			fmt.Println()
		}
	}
	
	// Final newline if needed
	if today.Weekday() != time.Sunday {
		fmt.Println()
	}
}

func printJSON(data interface{}) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}
