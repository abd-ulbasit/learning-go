package service

import (
	"fmt"
	"strings"
	"task-manager/internal/database"
	"task-manager/internal/models"
	"time"

	"gorm.io/gorm"
)

// TaskService handles all business logic related to tasks
// 🧠 Go Refresher - Struct as Service:
// In Go, we often use structs to group related functionality
// This is similar to classes in OOP but more lightweight
type TaskService struct {
	db *gorm.DB
}

// NewTaskService creates a new instance of TaskService
// 🧠 Go Refresher - Constructor Pattern:
// Go doesn't have constructors, but we use "New" functions by convention
// This function returns a pointer to TaskService
func NewTaskService() *TaskService {
	return &TaskService{
		db: database.GetDB(),
	}
}

// CreateTask creates a new task in the database
// 🧠 Go Refresher - Pointer Parameters:
// We use *models.Task to avoid copying the entire struct
// The pointer allows us to modify the original struct (like setting ID after creation)
func (s *TaskService) CreateTask(task *models.Task) error {
	// Validate the task before creating
	if err := s.validateTask(task); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// 🧠 Go Refresher - GORM Create:
	// Create() adds a record to the database and updates the struct with generated ID
	if err := s.db.Create(task).Error; err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}

	return nil
}

// GetAllTasks retrieves all tasks from the database
// 🧠 Go Refresher - Slice Return Types:
// We return a slice of Task structs, not pointers
// We also return error as second value (Go's multiple return values pattern)
func (s *TaskService) GetAllTasks() ([]models.Task, error) {
	var tasks []models.Task

	// 🧠 Go Refresher - GORM Find:
	// Find() retrieves all records matching the condition
	// &tasks passes the address of the slice so GORM can populate it
	if err := s.db.Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("failed to retrieve tasks: %w", err)
	}

	return tasks, nil
}

// GetTaskByID retrieves a task by its ID
func (s *TaskService) GetTaskByID(id uint) (*models.Task, error) {
	var task models.Task

	// 🧠 Go Refresher - GORM First:
	// First() gets the first record matching the condition.
	// If the second parameter is a scalar (int, uint, string), GORM treats it as a primary key lookup.
	// For example, db.First(&task, id) is equivalent to: SELECT * FROM tasks WHERE id = ? LIMIT 1
	if err := s.db.First(&task, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("task with ID %d not found", id)
		}
		return nil, fmt.Errorf("failed to retrieve task: %w", err)
	}

	return &task, nil
}

// UpdateTask updates an existing task
func (s *TaskService) UpdateTask(task *models.Task) error {
	// Validate the updated task
	if err := s.validateTask(task); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// 🧠 Go Refresher - GORM Save:
	// Save() updates all fields of the record
	if err := s.db.Save(task).Error; err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	return nil
}

// DeleteTask removes a task from the database.
// If hardDelete is true, performs a permanent delete (hard delete).
func (s *TaskService) DeleteTask(id uint, hardDelete bool) error {
	var result *gorm.DB
	if hardDelete {
		// Hard delete: permanently remove the record
		result = s.db.Unscoped().Delete(&models.Task{}, id)
	} else {
		// Soft delete: sets deleted_at timestamp
		result = s.db.Delete(&models.Task{}, id)
	}

	if result.Error != nil {
		return fmt.Errorf("failed to delete task: %w", result.Error)
	}

	// 🧠 Go Refresher - RowsAffected:
	// Check if any rows were actually affected by the operation
	if result.RowsAffected == 0 {
		return fmt.Errorf("task with ID %d not found", id)
	}

	return nil
}

// SearchTasks searches for tasks based on various criteria
// 🧠 Go Refresher - Struct Parameters:
// We use a struct to group related search parameters
// This makes the function signature cleaner and more extensible
type SearchCriteria struct {
	Query    string              `json:"query"`
	Status   models.TaskStatus   `json:"status"`
	Priority models.TaskPriority `json:"priority"`
	Category string              `json:"category"`
	Tag      string              `json:"tag"`
}

func (s *TaskService) SearchTasks(criteria SearchCriteria) ([]models.Task, error) {
	var tasks []models.Task

	// Start with base query
	query := s.db.Model(&models.Task{})

	// 🧠 Go Refresher - String Methods:
	// strings.TrimSpace() removes leading and trailing whitespace
	// We check if the string is not empty before adding to query
	if strings.TrimSpace(criteria.Query) != "" {
		// Search in title and description
		searchTerm := "%" + criteria.Query + "%"
		query = query.Where("title ILIKE ? OR description ILIKE ?", searchTerm, searchTerm)
	}

	if criteria.Status != "" {
		query = query.Where("status = ?", criteria.Status)
	}

	if criteria.Priority != "" {
		query = query.Where("priority = ?", criteria.Priority)
	}

	if strings.TrimSpace(criteria.Category) != "" {
		query = query.Where("category ILIKE ?", "%"+criteria.Category+"%")
	}

	if strings.TrimSpace(criteria.Tag) != "" {
		// PostgreSQL array contains operation
		query = query.Where("? = ANY(tags)", criteria.Tag)
	}

	// Execute the query
	if err := query.Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("failed to search tasks: %w", err)
	}

	return tasks, nil
}

// GetTasksByStatus retrieves tasks filtered by status
func (s *TaskService) GetTasksByStatus(status models.TaskStatus) ([]models.Task, error) {
	var tasks []models.Task

	if err := s.db.Where("status = ?", status).Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("failed to retrieve tasks by status: %w", err)
	}

	return tasks, nil
}

// GetOverdueTasks retrieves tasks that are past their due date
func (s *TaskService) GetOverdueTasks() ([]models.Task, error) {
	var tasks []models.Task

	// 🧠 Go Refresher - Time Operations:
	// time.Now() gets the current time
	// We query for tasks where due_date is not null and is before now
	now := time.Now()
	if err := s.db.Where("due_date IS NOT NULL AND due_date < ? AND status != ?",
		now, models.TaskStatusCompleted).Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("failed to retrieve overdue tasks: %w", err)
	}

	return tasks, nil
}

// GetTaskStats returns statistics about tasks
// 🧠 Go Refresher - Anonymous Structs:
// We can define structs inline for simple return types
func (s *TaskService) GetTaskStats() (struct {
	Total      int64 `json:"total"`
	Pending    int64 `json:"pending"`
	InProgress int64 `json:"in_progress"`
	Completed  int64 `json:"completed"`
	Overdue    int64 `json:"overdue"`
}, error) {

	// Initialize return struct with zero values
	stats := struct {
		Total      int64 `json:"total"`
		Pending    int64 `json:"pending"`
		InProgress int64 `json:"in_progress"`
		Completed  int64 `json:"completed"`
		Overdue    int64 `json:"overdue"`
	}{}

	// Get total count
	if err := s.db.Model(&models.Task{}).Count(&stats.Total).Error; err != nil {
		return stats, fmt.Errorf("failed to get total task count: %w", err)
	}

	// Get count by status
	if err := s.db.Model(&models.Task{}).Where("status = ?", models.TaskStatusPending).Count(&stats.Pending).Error; err != nil {
		return stats, fmt.Errorf("failed to get pending task count: %w", err)
	}

	if err := s.db.Model(&models.Task{}).Where("status = ?", models.TaskStatusInProgress).Count(&stats.InProgress).Error; err != nil {
		return stats, fmt.Errorf("failed to get in-progress task count: %w", err)
	}

	if err := s.db.Model(&models.Task{}).Where("status = ?", models.TaskStatusCompleted).Count(&stats.Completed).Error; err != nil {
		return stats, fmt.Errorf("failed to get completed task count: %w", err)
	}

	// Get overdue count
	now := time.Now()
	if err := s.db.Model(&models.Task{}).Where("due_date IS NOT NULL AND due_date < ? AND status != ?",
		now, models.TaskStatusCompleted).Count(&stats.Overdue).Error; err != nil {
		return stats, fmt.Errorf("failed to get overdue task count: %w", err)
	}

	return stats, nil
}

// validateTask performs validation on task data
// 🧠 Go Refresher - Private Methods:
// Methods starting with lowercase letters are private to the package
func (s *TaskService) validateTask(task *models.Task) error {
	// 🧠 Go Refresher - String Validation:
	// strings.TrimSpace() removes whitespace, then we check if empty
	if strings.TrimSpace(task.Title) == "" {
		return fmt.Errorf("task title is required")
	}

	// Validate status
	if !task.Status.IsValid() {
		return fmt.Errorf("invalid task status: %s", task.Status)
	}

	// Validate priority
	if !task.Priority.IsValid() {
		return fmt.Errorf("invalid task priority: %s", task.Priority)
	}

	// Validate due date is not in the past (for new tasks)
	if task.DueDate != nil && task.DueDate.Before(time.Now()) && task.ID == 0 {
		return fmt.Errorf("due date cannot be in the past")
	}

	return nil
}

// NOTE: Go's net/http package handles each incoming HTTP request in a separate goroutine.
// There is no fixed upper limit set by the package itself; Go can handle thousands of concurrent requests,
// limited only by available system resources (CPU, memory, and OS thread limits).
// In practice, Go's HTTP server is highly concurrent and scales well for I/O-bound workloads.
// However, bottlenecks may occur due to database connections, system limits, or application logic.

// NOTE: If this service is used in an HTTP server, each incoming request is handled in its own goroutine by the net/http package.
// This means if one request takes 10 seconds (e.g., a slow DB operation), only that request's goroutine is blocked.
// Other requests are handled concurrently and are NOT blocked or waited for.
// However, if the DB itself is overloaded or has connection limits, all requests may slow down due to resource contention.

// NOTE: Go's goroutines are lightweight and you can spawn thousands or even millions of them.
// The actual number of goroutines that can run in true parallel depends on GOMAXPROCS (usually set to the number of CPU cores).
// For a 10-core CPU, Go can execute up to 10 goroutines truly in parallel (for CPU-bound tasks).
// For I/O-bound tasks (like waiting on DB/network), goroutines are scheduled efficiently and many more can be "active" (waiting or running).
// If most requests are blocked on CreateTask (e.g., DB takes 10-20 seconds), Go will keep scheduling new goroutines as requests arrive.
// The practical max parallel processing is determined by CPU, memory, and other system resources, but Go will not block new requests unless you hit OS or resource limits.
// If the DB is not a bottleneck, Go's HTTP server can handle thousands of concurrent requests, even with long waits, as long as system resources allow.
