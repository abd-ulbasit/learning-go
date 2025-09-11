package main

import "task-manager/cmd"

// 🧠 Go Refresher - main Function:
// The main function is the entry point of a Go program
// It must be in the main package and have no parameters or return values
func main() {
	// 🧠 Go Refresher - Package Import and Function Calls:
	// We import the cmd package and call its Execute function
	// This starts the Cobra CLI application
	cmd.Execute()
}
