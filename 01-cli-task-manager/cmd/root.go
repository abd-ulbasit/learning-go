package cmd

import (
	"fmt"
	"os"
	"task-manager/internal/database"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// 🧠 Go Refresher - Package-level Variables:
// Variables declared at package level are available to all functions in the package
var cfgFile string

// rootCmd represents the base command when called without any subcommands
// 🧠 Go Refresher - Cobra CLI Structure:
// Cobra uses a tree structure where rootCmd is the main command
// and other commands are added as children
var rootCmd = &cobra.Command{
	Use:   "task-manager",
	Short: "A CLI task manager built with Go",
	Long: `Task Manager is a command-line application for managing your daily tasks.
It allows you to create, update, list, and delete tasks with support for
priorities, categories, tags, and due dates.

Examples:
  task-manager add "Learn Go" --priority high --category learning
  task-manager list --status pending
  task-manager update 1 --status completed
  task-manager delete 1`,

	// 🧠 Go Refresher - Function Fields in Structs:
	// In Go, functions are first-class values and can be assigned to struct fields
	// This function runs when the root command is executed without subcommands
	Run: func(cmd *cobra.Command, args []string) {
		// If no subcommand is provided, show the help
		cmd.Help()
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
// 🧠 Go Refresher - Exported Functions:
// Functions starting with uppercase letters are exported (public)
// This allows other packages to call this function
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		// 🧠 Go Refresher - os.Exit:
		// os.Exit terminates the program with the given exit code
		// Exit code 1 indicates an error occurred
		os.Exit(1)
	}
}

// init function runs automatically when the package is imported
// 🧠 Go Refresher - init Function:
// init() functions run automatically when a package is imported
// They're used for package initialization
func init() {
	// Register initConfig to run after flags are parsed (when Execute() is called in main)
	cobra.OnInitialize(initConfig)

	// Set up persistent flag binding; Cobra will set cfgFile before calling initConfig
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.task-manager.yaml)")

	// Local flags are only available to this specific command
	// Uncomment the following line if you want to add local flags
	// rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

// initConfig reads in config file and ENV variables if set.
// initConfig is called by Cobra after flags are parsed and cfgFile is set
func initConfig() {
	// cfgFile is set by Cobra if the user provides --config; otherwise, it remains ""
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// 🧠 Go Refresher - Error Handling:
		// Functions in Go commonly return (value, error)
		// We must check the error before using the value
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		// Search config in home directory with name ".task-manager" (without extension).
		viper.AddConfigPath(home)
		viper.AddConfigPath(".")
		viper.SetConfigType("yaml")
		viper.SetConfigName(".task-manager")
	}

	// 🧠 Go Refresher - Environment Variables:
	// AutomaticEnv tells viper to automatically bind environment variables
	// Environment variables will override config file values
	viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}

	// Initialize database connection
	initDatabase()
}

// initDatabase initializes the database connection
func initDatabase() {
	// 🧠 Go Refresher - Struct Initialization:
	// We can initialize structs using struct literals
	// viper.GetString() retrieves configuration values with defaults
	config := database.DatabaseConfig{
		Host:     viper.GetString("database.host"),
		Port:     viper.GetInt("database.port"),
		User:     viper.GetString("database.user"),
		Password: viper.GetString("database.password"),
		DBName:   viper.GetString("database.dbname"),
		SSLMode:  viper.GetString("database.sslmode"),
	}

	// Set default values if not configured
	// 🧠 Go Refresher - Zero Values and Conditionals:
	// Go initializes variables to their zero values
	// For strings, the zero value is an empty string ""
	// For integers, the zero value is 0
	if config.Host == "" {
		config.Host = "localhost"
	}
	if config.Port == 0 {
		config.Port = 5432
	}
	if config.User == "" {
		config.User = "postgres"
	}
	if config.Password == "" {
		config.Password = "password"
	}
	if config.DBName == "" {
		config.DBName = "taskmanager"
	}
	if config.SSLMode == "" {
		config.SSLMode = "disable"
	}

	// Connect to database
	if err := database.Connect(config); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect to database: %v\n", err)
		os.Exit(1)
	}

	// Run migrations
	if err := database.Migrate(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to run database migrations: %v\n", err)
		os.Exit(1)
	}
}

// Note: When you run the program with no arguments, Cobra's built-in help system
// prints the command description (from the Long field) plus auto-generated sections:
// Usage, Available Commands, Flags, and additional help instructions.
// This is standard Cobra behavior when cmd.Help() is called.
// prints the command description (from the Long field) plus auto-generated sections:
// Usage, Available Commands, Flags, and additional help instructions.
// This is standard Cobra behavior when cmd.Help() is called.
