package cmd

import (
	"fmt"
	"strconv"

	"task-manager/internal/service"

	"github.com/spf13/cobra"
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete [taskID]",
	Short: "Delete a task by ID",
	Long: `Delete a task permanently or mark it as deleted (soft delete).
	
By default, this performs a "soft delete" which marks the task as deleted
but keeps it in the database. This allows for potential recovery later.

Use the --hard flag to permanently delete the task from the database.

Example:
  task-manager delete 1         # Soft delete task with ID 1
  task-manager delete 2 --hard  # Permanently delete task with ID 2`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		// LEARNING POINT: Command-line Arguments in Cobra
		// args[0] contains the first argument after the command name
		// In this case, it's the taskID to delete
		taskIDStr := args[0]

		// LEARNING POINT: String to Int Conversion
		// We use ParseInt to convert the string ID to an integer
		taskID, err := strconv.ParseInt(taskIDStr, 10, 64)
		if err != nil {
			fmt.Println("❌ Invalid task ID:", err)
			return
		}

		// LEARNING POINT: Boolean Flags
		// GetBool retrieves the value of a boolean flag
		// If the flag is not set, it returns the default value (false in this case)
		hardDelete, _ := cmd.Flags().GetBool("hard")

		// Create a task service and delete the task
		taskService := service.NewTaskService()

		// LEARNING POINT: Type Conversion
		// Converting int64 from ParseInt to uint which DeleteTask expects
		err = taskService.DeleteTask(uint(taskID), hardDelete)
		if err != nil {
			fmt.Printf("❌ %v\n", err)
			return
		}

		// LEARNING POINT: User Feedback
		// Provide clear feedback about what action was taken
		if hardDelete {
			fmt.Printf("🗑️ Task #%d has been permanently deleted\n", taskID)
		} else {
			fmt.Printf("🗑️ Task #%d has been moved to trash\n", taskID)
			fmt.Println("Note: You can still recover it by querying the database directly")
		}
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)

	// LEARNING POINT: Boolean Flags
	// Boolean flags don't require a value - their presence indicates true
	// Example: --hard vs --title="New Title"
	deleteCmd.Flags().BoolP("hard", "H", false, "Permanently delete the task (hard delete)")
}
