package cmd

import (
	"fmt"
	"strings"
	"time"
	"task-manager/internal/models"
	"task-manager/internal/service"

	"github.com/spf13/cobra"
	"github.com/lib/pq"
)

// 🧠 Go Refresher - Package-level Variables for Flags:
// We declare variables at package level to hold flag values
// These will be populated by Cobra when the command is executed
var (
	addDescription string
	addPriority    string
	addCategory    string
	addTags        []string
	addDueDate     string
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add [title]",
	Short: "Add a new task",
	Long: `Add a new task to your task manager.

You can specify various properties of the task using flags:
- Priority: low, medium, high, urgent
- Category: Any string to categorize your tasks
- Tags: Multiple tags to label your task
- Due date: Date in YYYY-MM-DD format

Examples:
  task-manager add "Learn Go structs and interfaces"
  task-manager add "Buy groceries" --priority high --category personal
  task-manager add "Code review" --priority medium --tags work,code --due 2024-01-15
  task-manager add "Meeting prep" --description "Prepare slides for team meeting" --category work`,
	
	// 🧠 Go Refresher - Command Arguments:
	// Args field validates the number and type of arguments
	// cobra.ExactArgs(1) means exactly one argument is required
	Args: cobra.ExactArgs(1),
	
	// 🧠 Go Refresher - Function as Struct Field:
	// RunE is similar to Run but allows returning an error
	// This is the main function that executes when the command is called
	RunE: func(cmd *cobra.Command, args []string) error {
		// 🧠 Go Refresher - Slice Indexing:
		// args is a slice of strings, args[0] is the first argument
		title := strings.TrimSpace(args[0])
		
		// Validate required fields
		if title == "" {
			return fmt.Errorf("task title cannot be empty")
		}

		// Create a new task struct
		// 🧠 Go Refresher - Struct Initialization:
		// We initialize a struct using struct literal syntax
		// Fields not specified will have their zero values
		task := &models.Task{
			Title:       title,
			Description: addDescription,
			Status:      models.TaskStatusPending, // New tasks start as pending
			Category:    addCategory,
			Tags:        pq.StringArray(addTags), // Convert []string to pq.StringArray
		}

		// Parse and set priority
		if addPriority != "" {
			// 🧠 Go Refresher - Type Conversion:
			// We convert the string to our custom TaskPriority type
			priority := models.TaskPriority(strings.ToLower(addPriority))
			if !priority.IsValid() {
				return fmt.Errorf("invalid priority '%s'. Valid options: low, medium, high, urgent", addPriority)
			}
			task.Priority = priority
		} else {
			// Default priority
			task.Priority = models.TaskPriorityMedium
		}

		// Parse and set due date if provided
		if addDueDate != "" {
			// 🧠 Go Refresher - Time Parsing:
			// time.Parse converts a string to time.Time using a layout
			// Go uses a specific reference time for layouts: "2006-01-02 15:04:05"
			dueDate, err := time.Parse("2006-01-02", addDueDate)
			if err != nil {
				return fmt.Errorf("invalid due date format '%s'. Use YYYY-MM-DD format", addDueDate)
			}
			
			// Check if due date is in the past
			if dueDate.Before(time.Now().Truncate(24 * time.Hour)) {
				return fmt.Errorf("due date cannot be in the past")
			}
			
			task.DueDate = &dueDate
		}

		// Create the task service and add the task
		// 🧠 Go Refresher - Service Pattern:
		// We use a service layer to handle business logic
		// This keeps our command handlers thin and focused
		taskService := service.NewTaskService()
		
		err := taskService.CreateTask(task)
		if err != nil {
			return fmt.Errorf("failed to create task: %w", err)
		}

		// 🧠 Go Refresher - Success Output:
		// Print confirmation message to the user
		fmt.Printf("✅ Task created successfully!\n")
		fmt.Printf("ID: %d\n", task.ID)
		fmt.Printf("Title: %s\n", task.Title)
		if task.Description != "" {
			fmt.Printf("Description: %s\n", task.Description)
		}
		fmt.Printf("Priority: %s\n", task.Priority.String())
		fmt.Printf("Status: %s\n", task.Status.String())
		if task.Category != "" {
			fmt.Printf("Category: %s\n", task.Category)
		}
		if len(task.Tags) > 0 {
			// 🧠 Go Refresher - strings.Join:
			// Join concatenates slice elements with a separator
			// Convert pq.StringArray to []string for Join
			fmt.Printf("Tags: %s\n", strings.Join([]string(task.Tags), ", "))
		}
		if task.DueDate != nil {
			// 🧠 Go Refresher - Time Formatting:
			// Format converts time.Time to string using the same reference layout
			fmt.Printf("Due Date: %s\n", task.DueDate.Format("2006-01-02"))
		}
		fmt.Printf("Created: %s\n", task.CreatedAt.Format("2006-01-02 15:04:05"))

		return nil
	},
}

// init function adds the command to root and defines flags
func init() {
	// 🧠 Go Refresher - Adding Subcommands:
	// AddCommand makes addCmd a subcommand of rootCmd
	rootCmd.AddCommand(addCmd)

	// 🧠 Go Refresher - Command Flags:
	// Flags provide options that modify command behavior
	// StringVar binds the flag value to a variable
	
	// String flags with default values
	addCmd.Flags().StringVarP(&addDescription, "description", "d", "", "Task description")
	addCmd.Flags().StringVarP(&addPriority, "priority", "p", "", "Task priority (low, medium, high, urgent)")
	addCmd.Flags().StringVarP(&addCategory, "category", "c", "", "Task category")
	addCmd.Flags().StringVarP(&addDueDate, "due", "", "", "Due date (YYYY-MM-DD format)")
	
	// 🧠 Go Refresher - Slice Flags:
	// StringSliceVarP allows multiple values for the same flag
	// Users can use: --tags tag1,tag2,tag3 or --tags tag1 --tags tag2
	addCmd.Flags().StringSliceVarP(&addTags, "tags", "t", []string{}, "Task tags (comma-separated)")

	// 🧠 Go Refresher - Flag Examples and Help:
	// We can add examples to help users understand flag usage
	addCmd.Example = `  # Add a simple task
  task-manager add "Review code"

  # Add a task with full details
  task-manager add "Prepare presentation" \
    --description "Prepare slides for quarterly review" \
    --priority high \
    --category work \
    --tags presentation,work,quarterly \
    --due 2024-01-15

  # Add a personal task
  task-manager add "Buy birthday gift" \
    --priority medium \
    --category personal \
    --due 2024-01-20`
}
