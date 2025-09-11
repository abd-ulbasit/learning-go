package cmd

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"
	"task-manager/internal/models"
	"task-manager/internal/service"

	"github.com/spf13/cobra"
)

// Flags for the list command
var (
	listStatus   string
	listPriority string
	listCategory string
	listTag      string
	listAll      bool
	listOverdue  bool
	listStats    bool
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List tasks",
	Long: `List tasks with various filtering options.

You can filter tasks by status, priority, category, or tags.
Use --all to show completed and cancelled tasks.
Use --overdue to show only overdue tasks.
Use --stats to show task statistics.

Examples:
  task-manager list                    # List pending and in-progress tasks
  task-manager list --all              # List all tasks including completed
  task-manager list --status pending   # List only pending tasks
  task-manager list --priority high    # List only high priority tasks
  task-manager list --category work    # List tasks in work category
  task-manager list --tag urgent       # List tasks with urgent tag
  task-manager list --overdue          # List overdue tasks
  task-manager list --stats            # Show task statistics`,

	RunE: func(cmd *cobra.Command, args []string) error {
		taskService := service.NewTaskService()

		// Handle stats display
		if listStats {
			return displayStats(taskService)
		}

		// Handle overdue tasks
		if listOverdue {
			return displayOverdueTasks(taskService)
		}

		// Build search criteria
		// 🧠 Go Refresher - Struct Initialization:
		// We create a struct with the search criteria from flags
		criteria := service.SearchCriteria{
			Category: listCategory,
			Tag:      listTag,
		}

		// Parse and validate status filter
		if listStatus != "" {
			status := models.TaskStatus(strings.ToLower(listStatus))
			if !status.IsValid() {
				return fmt.Errorf("invalid status '%s'. Valid options: pending, in_progress, completed, cancelled", listStatus)
			}
			criteria.Status = status
		}

		// Parse and validate priority filter
		if listPriority != "" {
			priority := models.TaskPriority(strings.ToLower(listPriority))
			if !priority.IsValid() {
				return fmt.Errorf("invalid priority '%s'. Valid options: low, medium, high, urgent", listPriority)
			}
			criteria.Priority = priority
		}

		// Get tasks based on criteria
		var tasks []models.Task
		var err error

		if hasSearchCriteria(criteria) {
			// Use search if any criteria are provided
			tasks, err = taskService.SearchTasks(criteria)
		} else if listAll {
			// Get all tasks
			tasks, err = taskService.GetAllTasks()
		} else {
			// Default: get non-completed tasks
			pendingTasks, err1 := taskService.GetTasksByStatus(models.TaskStatusPending)
			if err1 != nil {
				return fmt.Errorf("failed to get pending tasks: %w", err1)
			}
			
			inProgressTasks, err2 := taskService.GetTasksByStatus(models.TaskStatusInProgress)
			if err2 != nil {
				return fmt.Errorf("failed to get in-progress tasks: %w", err2)
			}

			// 🧠 Go Refresher - Slice Concatenation:
			// append can concatenate slices using the ... operator
			tasks = append(pendingTasks, inProgressTasks...)
		}

		if err != nil {
			return fmt.Errorf("failed to retrieve tasks: %w", err)
		}

		// Display tasks
		return displayTasks(tasks)
	},
}

// hasSearchCriteria checks if any search criteria are provided
// 🧠 Go Refresher - Helper Functions:
// Breaking logic into small, focused functions makes code more readable
func hasSearchCriteria(criteria service.SearchCriteria) bool {
	return criteria.Status != "" || criteria.Priority != "" || 
		   criteria.Category != "" || criteria.Tag != ""
}

// displayTasks shows tasks in a formatted table
func displayTasks(tasks []models.Task) error {
	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return nil
	}

	// 🧠 Go Refresher - tabwriter:
	// tabwriter.Writer creates aligned columns for better formatting
	// The parameters control minimum width, tab width, padding, and flags
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	defer w.Flush() // 🧠 Go Refresher - defer: ensures Flush() is called before function returns

	// Print header
	fmt.Fprintln(w, "ID\tTITLE\tSTATUS\tPRIORITY\tCATEGORY\tDUE DATE\tTAGS")
	fmt.Fprintln(w, "--\t-----\t------\t--------\t--------\t--------\t----")

	// 🧠 Go Refresher - Range with Index and Value:
	// range returns both index and value; we only need the value here
	for _, task := range tasks {
		// Format due date
		var dueDateStr string
		if task.DueDate != nil {
			dueDateStr = task.DueDate.Format("2006-01-02")
			
			// 🧠 Go Refresher - Method Calls on Structs:
			// We call IsOverdue() method on the task struct
			if task.IsOverdue() {
				dueDateStr += " (OVERDUE!)"
			}
		} else {
			dueDateStr = "-"
		}

		// Format tags
		var tagsStr string
		if len(task.Tags) > 0 {
			tagsStr = strings.Join([]string(task.Tags), ", ")
		} else {
			tagsStr = "-"
		}

		// Format category
		category := task.Category
		if category == "" {
			category = "-"
		}

		// Print task row
		// 🧠 Go Refresher - String Formatting:
		// %d for integers, %s for strings
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\t%s\n",
			task.ID,
			task.Title,
			task.Status.String(),
			task.Priority.String(),
			category,
			dueDateStr,
			tagsStr)
	}

	fmt.Printf("\nTotal: %d task(s)\n", len(tasks))
	return nil
}

// displayStats shows task statistics
func displayStats(taskService *service.TaskService) error {
	stats, err := taskService.GetTaskStats()
	if err != nil {
		return fmt.Errorf("failed to get task statistics: %w", err)
	}

	fmt.Println("📊 Task Statistics")
	fmt.Println("==================")
	fmt.Printf("Total Tasks:     %d\n", stats.Total)
	fmt.Printf("Pending:         %d\n", stats.Pending)
	fmt.Printf("In Progress:     %d\n", stats.InProgress)
	fmt.Printf("Completed:       %d\n", stats.Completed)
	fmt.Printf("Overdue:         %d\n", stats.Overdue)

	// Calculate completion rate
	// 🧠 Go Refresher - Type Conversion and Division:
	// Convert int64 to float64 for accurate percentage calculation
	if stats.Total > 0 {
		completionRate := float64(stats.Completed) / float64(stats.Total) * 100
		fmt.Printf("Completion Rate: %.1f%%\n", completionRate)
	}

	return nil
}

// displayOverdueTasks shows only overdue tasks with special formatting
func displayOverdueTasks(taskService *service.TaskService) error {
	tasks, err := taskService.GetOverdueTasks()
	if err != nil {
		return fmt.Errorf("failed to get overdue tasks: %w", err)
	}

	if len(tasks) == 0 {
		fmt.Println("🎉 No overdue tasks!")
		return nil
	}

	fmt.Printf("⚠️  You have %d overdue task(s):\n\n", len(tasks))

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	defer w.Flush()

	fmt.Fprintln(w, "ID\tTITLE\tDUE DATE\tDAYS OVERDUE\tSTATUS\tPRIORITY")
	fmt.Fprintln(w, "--\t-----\t--------\t------------\t------\t--------")

	for _, task := range tasks {
		// Calculate days overdue
		// 🧠 Go Refresher - Time Calculations:
		// time.Since returns a Duration, Hours() converts to hours
		daysOverdue := int(time.Since(*task.DueDate).Hours() / 24)
		
		fmt.Fprintf(w, "%d\t%s\t%s\t%d\t%s\t%s\n",
			task.ID,
			task.Title,
			task.DueDate.Format("2006-01-02"),
			daysOverdue,
			task.Status.String(),
			task.Priority.String())
	}

	return nil
}

func init() {
	rootCmd.AddCommand(listCmd)

	// Add flags for filtering
	listCmd.Flags().StringVar(&listStatus, "status", "", "Filter by status (pending, in_progress, completed, cancelled)")
	listCmd.Flags().StringVar(&listPriority, "priority", "", "Filter by priority (low, medium, high, urgent)")
	listCmd.Flags().StringVar(&listCategory, "category", "", "Filter by category")
	listCmd.Flags().StringVar(&listTag, "tag", "", "Filter by tag")
	listCmd.Flags().BoolVar(&listAll, "all", false, "Show all tasks including completed and cancelled")
	listCmd.Flags().BoolVar(&listOverdue, "overdue", false, "Show only overdue tasks")
	listCmd.Flags().BoolVar(&listStats, "stats", false, "Show task statistics")

	// Add examples
	listCmd.Example = `  # List active tasks (default)
  task-manager list

  # List all tasks
  task-manager list --all

  # List by status
  task-manager list --status completed

  # List by priority
  task-manager list --priority high

  # List by category
  task-manager list --category work

  # List by tag
  task-manager list --tag urgent

  # Show overdue tasks
  task-manager list --overdue

  # Show statistics
  task-manager list --stats`
}
