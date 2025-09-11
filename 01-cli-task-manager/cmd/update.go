package cmd

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"task-manager/internal/models"
	"task-manager/internal/service"

	"github.com/spf13/cobra"
)

// updateCmd represents the update command
var updateCmd = &cobra.Command{
	Use:   "update [taskID]",
	Short: "Update an existing task",
	Long: `Update an existing task by ID with new values.
	
You can update any of the task's attributes including title, description,
status, priority, category, due date, and tags.

Example:
  task-manager update 1 --title "Updated Task Title" --status completed
  task-manager update 3 --priority high --add-tags "urgent,review"
  task-manager update 2 --remove-tags "old" --due-date 2025-12-31`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		// LEARNING POINT: Type conversion in Go
		// ParseInt converts a string to int64 with the specified base and bit size
		// We use base 10 (decimal) and 0 bit size which uses the native int size
		taskID, err := strconv.ParseInt(args[0], 10, 0)
		if err != nil {
			fmt.Println("❌ Invalid task ID:", err)
			return
		}

		// LEARNING POINT: Retrieving flags with type safety
		// Each flag is retrieved with its appropriate type using the correct flag getter
		title, _ := cmd.Flags().GetString("title")
		description, _ := cmd.Flags().GetString("description")
		statusStr, _ := cmd.Flags().GetString("status")
		priorityStr, _ := cmd.Flags().GetString("priority")
		category, _ := cmd.Flags().GetString("category")
		dueDateStr, _ := cmd.Flags().GetString("due-date")
		addTagsStr, _ := cmd.Flags().GetString("add-tags")
		removeTagsStr, _ := cmd.Flags().GetString("remove-tags")

		// LEARNING POINT: Zero values in Go
		// Each type in Go has a "zero value". For strings, it's ""
		// We check if the flag was explicitly set to avoid updating with zero values
		var dueDate *time.Time
		if dueDateStr != "" {
			parsedDate, err := time.Parse("2006-01-02", dueDateStr)
			if err != nil {
				fmt.Println("❌ Invalid date format. Please use YYYY-MM-DD")
				return
			}
			dueDate = &parsedDate
		}

		// Create a task service
		taskService := service.NewTaskService()

		// LEARNING POINT: Pointer semantics
		// We use a pointer to avoid unnecessary copying and to indicate
		// that we'll be modifying the task
		task, err := taskService.GetTaskByID(uint(taskID))
		if err != nil {
			fmt.Printf("❌ Failed to find task with ID %d: %v\n", taskID, err)
			return
		} // LEARNING POINT: Conditional updates
		// Only update fields that were explicitly provided by the user
		if title != "" {
			task.Title = title
		}
		if description != "" {
			task.Description = description
		}
		if statusStr != "" {
			// LEARNING POINT: Type conversion for custom types
			// Convert string to our custom TaskStatus type
			status := models.TaskStatus(statusStr)
			if !status.IsValid() {
				fmt.Println("❌ Invalid status. Valid values: pending, in-progress, completed, cancelled")
				return
			}
			task.Status = status
		}
		if priorityStr != "" {
			// LEARNING POINT: Type conversion for custom types
			priority := models.TaskPriority(priorityStr)
			if !priority.IsValid() {
				fmt.Println("❌ Invalid priority. Valid values: low, medium, high, urgent")
				return
			}
			task.Priority = priority
		}
		if category != "" {
			task.Category = category
		}
		if dueDate != nil {
			task.DueDate = dueDate
		}

		// LEARNING POINT: Working with slices and arrays
		// Handle tag additions and removals
		if addTagsStr != "" {
			// Add new tags
			newTags := parseTagsString(addTagsStr)

			// LEARNING POINT: Append to slices
			// Go's built-in append function adds elements to a slice
			// and returns a new slice if the capacity needs to grow
			for _, tag := range newTags {
				if !contains(task.Tags, tag) {
					task.Tags = append(task.Tags, tag)
				}
			}
		}

		if removeTagsStr != "" {
			// Remove tags
			tagsToRemove := parseTagsString(removeTagsStr)

			// LEARNING POINT: Filtering slices
			// In Go, filtering is done by creating a new slice and copying desired elements
			if len(tagsToRemove) > 0 {
				filteredTags := make([]string, 0, len(task.Tags))
				for _, tag := range task.Tags {
					if !contains(tagsToRemove, tag) {
						filteredTags = append(filteredTags, tag)
					}
				}
				task.Tags = filteredTags
			}
		}

		// Update the task
		err = taskService.UpdateTask(task)
		if err != nil {
			fmt.Printf("❌ Failed to update task: %v\n", err)
			return
		}

		fmt.Printf("✅ Task updated successfully!\n")
		fmt.Printf("ID: %d\n", task.ID)
		fmt.Printf("Title: %s\n", task.Title)
		fmt.Printf("Priority: %s\n", task.Priority)
		fmt.Printf("Status: %s\n", task.Status)
		fmt.Printf("Category: %s\n", task.Category)
		if task.DueDate != nil {
			fmt.Printf("Due Date: %s\n", task.DueDate.Format("2006-01-02"))
		}
		if len(task.Tags) > 0 {
			fmt.Printf("Tags: %v\n", task.Tags)
		}
	},
}

// LEARNING POINT: Helper functions
// Breaking down functionality into reusable helper functions

// parseTagsString splits a comma-separated string into a slice of strings
func parseTagsString(tagsStr string) []string {
	// LEARNING POINT: String manipulation
	// Split converts a string into a slice of strings based on a separator
	if tagsStr == "" {
		return []string{}
	}
	return strings.Split(tagsStr, ",")
}

// contains checks if a string exists in a slice
func contains(slice []string, item string) bool {
	// LEARNING POINT: Iterating through slices
	// Using range to iterate through a slice
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func init() {
	rootCmd.AddCommand(updateCmd)

	// LEARNING POINT: Command flags
	// These are the parameters that can be passed to the command
	// The format is: flag name, default value, and description
	updateCmd.Flags().String("title", "", "New title for the task")
	updateCmd.Flags().String("description", "", "New description for the task")
	updateCmd.Flags().String("status", "", "New status (pending, in-progress, completed, cancelled)")
	updateCmd.Flags().String("priority", "", "New priority (low, medium, high, urgent)")
	updateCmd.Flags().String("category", "", "New category for the task")
	updateCmd.Flags().String("due-date", "", "New due date in YYYY-MM-DD format")
	updateCmd.Flags().String("add-tags", "", "Tags to add (comma separated)")
	updateCmd.Flags().String("remove-tags", "", "Tags to remove (comma separated)")
}
