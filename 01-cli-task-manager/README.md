# Task Manager CLI

A powerful command-line task management application built with Go, featuring PostgreSQL persistence, advanced filtering, and comprehensive task organization capabilities.

## 🚀 Features

- ✅ **CRUD Operations**: Create, read, update, and delete tasks
- 🏷️ **Rich Task Properties**: Title, description, priority, status, category, tags, and due dates
- 🔍 **Advanced Filtering**: Search by status, priority, category, tags, and text
- 📊 **Statistics**: View task completion rates and overdue items
- 🗄️ **PostgreSQL Integration**: Reliable data persistence with GORM
- 🐳 **Docker Support**: Easy local development setup
- 🔧 **Configuration**: Flexible configuration via files or environment variables

## 🛠 Technologies Used

- **Language**: Go 1.21+
- **CLI Framework**: Cobra
- **Database**: PostgreSQL with GORM ORM
- **Configuration**: Viper
- **Logging**: Logrus
- **Containerization**: Docker & Docker Compose

## 📋 Prerequisites

- Go 1.21 or later
- Docker and Docker Compose
- Make (optional, for convenience commands)

## ⚡ Quick Start

### 1. Clone and Setup

```bash
cd 01-cli-task-manager
make dev-setup  # Installs deps, starts database, runs migrations
```

### 2. Build the Application

```bash
make build
```

### 3. Start Using

```bash
# Add your first task
./bin/task-manager add "Learn Go CLI development" --priority high --category learning

# List all tasks
./bin/task-manager list

# View statistics
./bin/task-manager list --stats
```

## 📖 Usage Guide

### Adding Tasks

```bash
# Simple task
task-manager add "Buy groceries"

# Task with full details
task-manager add "Prepare presentation" \
  --description "Prepare slides for quarterly review" \
  --priority high \
  --category work \
  --tags presentation,work,quarterly \
  --due 2024-01-15
```

### Listing Tasks

```bash
# List active tasks (default)
task-manager list

# List all tasks
task-manager list --all

# Filter by status
task-manager list --status completed
task-manager list --status pending

# Filter by priority
task-manager list --priority high

# Filter by category
task-manager list --category work

# Filter by tag
task-manager list --tag urgent

# Show only overdue tasks
task-manager list --overdue

# Show statistics
task-manager list --stats
```

### Task Properties

#### Statuses
- `pending` - Task is waiting to be started
- `in_progress` - Task is currently being worked on
- `completed` - Task is finished
- `cancelled` - Task was cancelled

#### Priorities
- `low` - Low priority
- `medium` - Medium priority (default)
- `high` - High priority
- `urgent` - Urgent priority

## 🔧 Configuration

### Using Configuration File

Create `.task-manager.yaml` in your home directory or project root:

```yaml
database:
  host: localhost
  port: 5432
  user: postgres
  password: password
  dbname: taskmanager
  sslmode: disable
```

### Using Environment Variables

```bash
export DATABASE_HOST=localhost
export DATABASE_PORT=5432
export DATABASE_USER=postgres
export DATABASE_PASSWORD=password
export DATABASE_DBNAME=taskmanager
export DATABASE_SSLMODE=disable
```

## 🐳 Development with Docker

### Start Development Environment

```bash
# Start PostgreSQL and Redis
make docker-up

# Or manually:
docker-compose up -d postgres redis
```

### Database Management

```bash
# Run migrations
make db-migrate

# Seed with sample data
make db-seed

# Reset database (⚠️ Deletes all data!)
make db-reset

# View logs
make docker-logs
```

### Database Admin (Optional)

Access pgAdmin at http://localhost:5050:
- Email: admin@taskmanager.local
- Password: admin

```bash
# Start with admin interface
docker-compose --profile admin up -d
```

## 🧪 Testing

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# View coverage report
open coverage.html
```

## 🔍 Code Quality

```bash
# Format code
make fmt

# Run linter
make lint

# Install development tools
make install-tools
```

## 📦 Building and Distribution

```bash
# Build for current platform
make build

# Build for all platforms
make build-all

# Clean build artifacts
make clean
```

## 🏗 Project Structure

```
01-cli-task-manager/
├── cmd/                    # CLI commands
│   ├── root.go            # Root command and configuration
│   ├── add.go             # Add task command
│   └── list.go            # List tasks command
├── internal/              # Private application code
│   ├── database/          # Database connection and setup
│   ├── models/            # Data models (Task, etc.)
│   └── service/           # Business logic layer
├── bin/                   # Built binaries
├── docker-compose.yml     # Local development services
├── Makefile              # Development automation
├── main.go               # Application entry point
└── README.md             # This file
```

## 🧠 Go Concepts Demonstrated

This project showcases many important Go concepts:

### Basic Go Features
- **Structs and Methods**: Task model with behavior
- **Interfaces**: GORM interfaces, service patterns
- **Error Handling**: Explicit error checking and wrapping
- **Package Organization**: Clean separation of concerns
- **Pointers vs Values**: When to use each

### Advanced Go Patterns
- **Service Layer**: Business logic separation
- **Repository Pattern**: Data access abstraction
- **Builder Pattern**: Cobra command building
- **Factory Pattern**: Service constructors

### Standard Library Usage
- **time Package**: Date parsing and formatting
- **strings Package**: Text manipulation
- **fmt Package**: Formatted I/O
- **os Package**: Environment interaction

### Third-Party Libraries
- **Cobra**: Professional CLI applications
- **GORM**: Object-relational mapping
- **Viper**: Configuration management
- **Logrus**: Structured logging

## 📚 Learning Objectives

By building this project, you'll learn:

1. **Go Fundamentals**: Syntax, types, control structures
2. **CLI Development**: Building user-friendly command-line tools
3. **Database Integration**: Working with PostgreSQL and GORM
4. **Error Handling**: Go's explicit error handling patterns
5. **Testing**: Writing and running tests in Go
6. **Project Structure**: Organizing Go applications
7. **Docker Integration**: Containerizing Go applications
8. **Configuration Management**: Handling app configuration
9. **Build Automation**: Using Makefiles for development tasks

## 🚀 Next Steps

After completing this project, you'll be ready to:

- Build more complex CLI applications
- Integrate with web APIs and microservices
- Add advanced features like authentication
- Deploy to cloud platforms
- Contribute to open-source Go projects

## 🤝 Contributing

This is a learning project, but improvements are welcome:

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Submit a pull request

## 📄 License

This project is part of the Go learning curriculum and is available for educational use.

---

**Happy Learning!** 🎉

This project is your first step towards mastering Go and building production-ready applications. Take your time to understand each concept and experiment with the code!
