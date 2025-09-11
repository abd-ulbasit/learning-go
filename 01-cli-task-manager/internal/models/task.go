package models

import (
	"database/sql/driver"
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"
)

// Task represents a single task in our task manager
//
// 🧠 Go Refresher - Structs:
// Structs in Go are custom types that group related data together.
// They're similar to classes in other languages but without methods by default.
// Field names starting with uppercase letters are exported (public).
type Task struct {
	// gorm.Model provides ID, CreatedAt, UpdatedAt, DeletedAt fields
	// This is called "embedding" in Go - we inherit these fields
	gorm.Model

	// Title is the main description of the task
	Title string `json:"title" gorm:"not null"`

	// Description provides more details about the task
	Description string `json:"description"`

	// Status represents the current state of the task
	// 🧠 Go Refresher - Custom Types:
	// We can create custom types based on existing types for better type safety
	Status TaskStatus `json:"status" gorm:"default:'pending'"`

	// Priority indicates how important this task is
	Priority TaskPriority `json:"priority" gorm:"default:'medium'"`

	// Category helps organize tasks into groups
	Category string `json:"category"`

	// DueDate is when the task should be completed
	// *time.Time means this field can be nil (optional)
	DueDate *time.Time `json:"due_date"`

	// Tags are labels that can be attached to tasks for filtering
	// 🧠 Go Refresher - PostgreSQL Arrays:
	// Using pq.StringArray for proper PostgreSQL array support
	Tags pq.StringArray `json:"tags" gorm:"type:text[]"`
}

// TaskStatus represents the possible states of a task
// 🧠 Go Refresher - Custom Types and Constants:
// We create a custom type for better type safety and clarity
type TaskStatus string

// Define possible task statuses as constants
// 🧠 Go Refresher - Constants:
// Constants are declared with 'const' and cannot be changed after declaration
// Using 'const' blocks for grouping related constants is idiomatic Go
const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusCancelled  TaskStatus = "cancelled"
)

// TaskPriority represents the importance level of a task
type TaskPriority string

const (
	TaskPriorityLow    TaskPriority = "low"
	TaskPriorityMedium TaskPriority = "medium"
	TaskPriorityHigh   TaskPriority = "high"
	TaskPriorityUrgent TaskPriority = "urgent"
)

// 🧠 Go Refresher - Methods:
// Methods in Go are functions with a receiver.
// The receiver is specified between 'func' and the function name.
// Methods can have either value receivers or pointer receivers.

// String returns a human-readable representation of the task status
// This method has a value receiver (TaskStatus, not *TaskStatus)
func (ts TaskStatus) String() string {
	switch ts {
	case TaskStatusPending:
		return "Pending"
	case TaskStatusInProgress:
		return "In Progress"
	case TaskStatusCompleted:
		return "Completed"
	case TaskStatusCancelled:
		return "Cancelled"
	default:
		return string(ts) // Return the actual value if not recognized
	}
}

// IsValid checks if the task status is one of the allowed values
func (ts TaskStatus) IsValid() bool {
	switch ts {
	case TaskStatusPending, TaskStatusInProgress, TaskStatusCompleted, TaskStatusCancelled:
		return true
	default:
		return false
	}
}

// Value implements the driver.Valuer interface for database storage
// This ensures GORM stores the raw string value, not the String() method result
func (ts TaskStatus) Value() (driver.Value, error) {
	return string(ts), nil
}

// String returns a human-readable representation of the task priority
func (tp TaskPriority) String() string {
	switch tp {
	case TaskPriorityLow:
		return "Low"
	case TaskPriorityMedium:
		return "Medium"
	case TaskPriorityHigh:
		return "High"
	case TaskPriorityUrgent:
		return "Urgent"
	default:
		return string(tp) // Return the actual value if not recognized
	}
}

// IsValid checks if the task priority is one of the allowed values
func (tp TaskPriority) IsValid() bool {
	switch tp {
	case TaskPriorityLow, TaskPriorityMedium, TaskPriorityHigh, TaskPriorityUrgent:
		return true
	default:
		return false
	}
}

// Value implements the driver.Valuer interface for database storage
// This ensures GORM stores the raw string value, not the String() method result
func (tp TaskPriority) Value() (driver.Value, error) {
	return string(tp), nil
}

// 🧠 Go Refresher - Pointer Receivers:
// When we need to modify the struct or when the struct is large,
// we use pointer receivers (*Task instead of Task)

// MarkCompleted sets the task status to completed
// This uses a pointer receiver because we're modifying the task
func (t *Task) MarkCompleted() {
	t.Status = TaskStatusCompleted
}

// MarkInProgress sets the task status to in progress
func (t *Task) MarkInProgress() {
	t.Status = TaskStatusInProgress
}

// IsOverdue checks if the task is past its due date
// This uses a value receiver because we're not modifying the task
func (t Task) IsOverdue() bool {
	if t.DueDate == nil {
		return false // No due date means it can't be overdue
	}
	return time.Now().After(*t.DueDate) && t.Status != TaskStatusCompleted
}

// AddTag adds a new tag to the task if it doesn't already exist
func (t *Task) AddTag(tag string) {
	// Check if tag already exists
	for _, existingTag := range t.Tags {
		if existingTag == tag {
			return // Tag already exists, don't add duplicate
		}
	}

	// 🧠 Go Refresher - Slice Operations:
	// append() adds elements to a slice and returns a new slice
	// We assign back to t.Tags because append might create a new underlying array
	t.Tags = append(t.Tags, tag)
}

// RemoveTag removes a tag from the task
func (t *Task) RemoveTag(tagToRemove string) {
	// Create a new slice without the tag to remove
	var newTags pq.StringArray
	for _, tag := range t.Tags {
		if tag != tagToRemove {
			newTags = append(newTags, tag)
		}
	}
	t.Tags = newTags
}

// HasTag checks if the task has a specific tag
func (t Task) HasTag(tag string) bool {
	for _, existingTag := range t.Tags {
		if existingTag == tag {
			return true
		}
	}
	return false
}
