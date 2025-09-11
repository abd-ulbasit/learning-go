package database

import (
	"fmt"
	"log"
	"task-manager/internal/models"

	"github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 🧠 Go Refresher - Package-level Variables:
// Variables declared at package level are available to all functions in the package
// Using 'var' declares a variable that will be initialized to its zero value
var db *gorm.DB

// DatabaseConfig holds database connection configuration
// 🧠 Go Refresher - Struct Tags:
// Struct tags provide metadata about struct fields
// They're commonly used for JSON serialization, validation, etc.
type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
	SSLMode  string `mapstructure:"sslmode"`
}

// Connect establishes a connection to the PostgreSQL database
// 🧠 Go Refresher - Functions:
// Functions in Go are declared with 'func' keyword
// They can return multiple values (common pattern: value, error)
func Connect(config DatabaseConfig) error {
	// 🧠 Go Refresher - String Formatting:
	// Sprintf formats a string without printing it (like printf but returns string)
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.Host, config.Port, config.User, config.Password, config.DBName, config.SSLMode)

	// 🧠 Go Refresher - Error Handling:
	// Go uses explicit error handling - functions return error as last value
	// We check if err != nil to handle errors
	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		// 🧠 Go Refresher - Error Wrapping:
		// fmt.Errorf creates a new error with formatted message
		// We can wrap the original error for more context
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Successfully connected to database")
	return nil
}

// GetDB returns the database instance
// 🧠 Go Refresher - Getters:
// Go doesn't have automatic getters/setters like other languages
// We create them manually when needed
func GetDB() *gorm.DB {
	// 🧠 Go Refresher - Nil Checks:
	// Always check for nil pointers before using them
	if db == nil {
		log.Fatal("Database connection is not initialized. Call Connect() first.")
	}
	return db
}

// Migrate runs database migrations
// It creates/updates tables based on our models
func Migrate() error {
	if db == nil {
		return fmt.Errorf("database connection is not initialized")
	}

	// 🧠 Go Refresher - Method Chaining:
	// GORM uses method chaining similar to jQuery or other fluent APIs
	// AutoMigrate automatically creates/updates tables based on struct definitions
	err := db.AutoMigrate(&models.Task{})
	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Println("Database migrations completed successfully")
	return nil
}

// Close closes the database connection
func Close() error {
	if db == nil {
		return nil // Nothing to close
	}

	// 🧠 Go Refresher - Interface Usage:
	// GORM's DB object implements different interfaces
	// We need to get the underlying sql.DB to close it
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	err = sqlDB.Close()
	if err != nil {
		return fmt.Errorf("failed to close database connection: %w", err)
	}

	log.Println("Database connection closed")
	return nil
}

// Seed populates the database with sample data for testing
// 🧠 Go Refresher - Slice Literals:
// We can create slices with initial values using slice literals
func Seed() error {
	if db == nil {
		return fmt.Errorf("database connection is not initialized")
	}

	// Create some sample tasks
	sampleTasks := []models.Task{
		{
			Title:       "Learn Go basics",
			Description: "Review Go syntax, types, and basic concepts",
			Status:      models.TaskStatusInProgress,
			Priority:    models.TaskPriorityHigh,
			Category:    "Learning",
			Tags:        pq.StringArray{"go", "programming", "learning"},
		},
		{
			Title:       "Build CLI application",
			Description: "Create a command-line task manager using Cobra",
			Status:      models.TaskStatusPending,
			Priority:    models.TaskPriorityMedium,
			Category:    "Project",
			Tags:        pq.StringArray{"go", "cli", "project"},
		},
		{
			Title:       "Set up database",
			Description: "Configure PostgreSQL and GORM for data persistence",
			Status:      models.TaskStatusCompleted,
			Priority:    models.TaskPriorityHigh,
			Category:    "Setup",
			Tags:        pq.StringArray{"database", "postgresql", "gorm"},
		},
	}

	// 🧠 Go Refresher - Range Loop:
	// 'range' iterates over slices, arrays, maps, channels, or strings
	// It returns index and value (we can ignore index with _)
	for _, task := range sampleTasks {
		// Check if task already exists (by title)
		var existingTask models.Task
		result := db.Where("title = ?", task.Title).First(&existingTask)

		// 🧠 Go Refresher - Error Handling with GORM:
		// GORM returns specific errors like ErrRecordNotFound
		if result.Error == gorm.ErrRecordNotFound {
			// Task doesn't exist, create it
			if err := db.Create(&task).Error; err != nil {
				return fmt.Errorf("failed to create sample task '%s': %w", task.Title, err)
			}
			log.Printf("Created sample task: %s", task.Title)
		}
	}

	log.Println("Database seeded successfully")
	return nil
}

// HealthCheck verifies that the database connection is working
func HealthCheck() error {
	if db == nil {
		return fmt.Errorf("database connection is not initialized")
	}

	// Get underlying sql.DB to perform ping
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// Ping tests the database connection
	err = sqlDB.Ping()
	if err != nil {
		return fmt.Errorf("database health check failed: %w", err)
	}

	return nil
}
