# Week 1: CLI Task Manager - Getting Started

## 🎯 This Week's Goal
Build a production-ready CLI task manager that refreshes your Go fundamentals while creating something genuinely useful.

## 📅 Daily Schedule (4 hours/day)

### Day 1: Project Setup & Go Refresher
**Time**: 4 hours
**Focus**: Environment setup, Go modules, basic CLI structure

#### Hour 1: Environment Setup
- [ ] Verify Go installation (`go version`)
- [ ] Initialize Go module
- [ ] Install PostgreSQL (Docker recommended)
- [ ] Set up project structure

#### Hour 2-3: Go Fundamentals Refresh
- [ ] Structs, methods, and interfaces
- [ ] Error handling patterns
- [ ] Working with slices and maps
- [ ] Basic CLI with Cobra

#### Hour 4: Database Setup
- [ ] PostgreSQL connection
- [ ] Basic table creation
- [ ] Simple CRUD operations

### Day 2: Core Task Management
**Focus**: Implement core task operations

#### Implementation Tasks:
- [ ] Task struct definition
- [ ] Add task functionality
- [ ] List tasks functionality
- [ ] Update task status
- [ ] Delete tasks

### Day 3: Advanced Features
**Focus**: Enhanced functionality and data persistence

#### Implementation Tasks:
- [ ] Task priorities and categories
- [ ] Due date handling
- [ ] Search and filtering
- [ ] Data validation

### Day 4: Database Migrations & Testing
**Focus**: Production readiness

#### Implementation Tasks:
- [ ] Database migrations setup
- [ ] Comprehensive testing
- [ ] Configuration management
- [ ] Error handling improvements

### Day 5: Polish & Documentation
**Focus**: Production deployment

#### Implementation Tasks:
- [ ] Logging implementation
- [ ] CLI help and documentation
- [ ] Docker containerization
- [ ] README and examples

---

## 🚀 Let's Start: Project Initialization

### Step 1: Initialize the Project
```bash
cd /Users/basit/projects/learning-go/01-cli-task-manager
```

I'll help you set this up right now!

### Project Structure We'll Build:
```
01-cli-task-manager/
├── cmd/
│   ├── root.go          # Root command
│   ├── add.go           # Add task command
│   ├── list.go          # List tasks command
│   ├── update.go        # Update task command
│   └── delete.go        # Delete task command
├── internal/
│   ├── config/          # Configuration management
│   ├── database/        # Database operations
│   ├── models/          # Data models
│   └── service/         # Business logic
├── migrations/          # Database migrations
├── tests/              # Test files
├── docker-compose.yml  # Local development
├── Dockerfile         # Container definition
├── go.mod             # Go modules
├── go.sum             # Dependencies
├── main.go            # Entry point
└── README.md          # Documentation
```

### Technologies You'll Learn:
- **Cobra CLI**: Professional CLI applications
- **GORM**: Go ORM for database operations
- **Viper**: Configuration management
- **Logrus**: Structured logging
- **Testify**: Testing framework
- **golang-migrate**: Database migrations

---

## 💡 Key Learning Points This Week

### Go Concepts You'll Master:
1. **Interfaces and Structs**: Task models and service interfaces
2. **Error Handling**: Proper error propagation and handling
3. **Package Organization**: Clean architecture principles
4. **Testing**: Unit and integration testing patterns
5. **Configuration**: Environment-based configuration
6. **Database Operations**: Connection pooling and transactions

### Professional Practices:
1. **Clean Code**: Proper naming, organization, and documentation
2. **Testing**: Comprehensive test coverage
3. **Error Handling**: Graceful error handling and user feedback
4. **Configuration**: Environment-based configuration
5. **Logging**: Structured logging for debugging and monitoring
6. **Documentation**: Clear README and code comments

---

## 🔧 Pre-Development Checklist

Before we start coding, let's verify your environment:

### Required Tools:
- [ ] Go 1.21+ installed
- [ ] Docker installed and running
- [ ] Git configured
- [ ] Code editor ready (VS Code recommended)
- [ ] Terminal ready

### Optional but Recommended:
- [ ] PostgreSQL client (like pgAdmin or CLI)
- [ ] Postman or similar for API testing (for later projects)
- [ ] AWS CLI configured (for later projects)

---

## 🎓 Success Criteria for Week 1

By the end of this week, you should have:

### Functional Requirements:
- [ ] CLI that can add, list, update, and delete tasks
- [ ] Tasks with priorities, categories, and due dates
- [ ] Search and filtering capabilities
- [ ] Data persistence with PostgreSQL
- [ ] Proper error handling and user feedback

### Technical Requirements:
- [ ] Clean, well-organized Go code
- [ ] Comprehensive test coverage (>80%)
- [ ] Database migrations working
- [ ] Docker containerization
- [ ] Professional README with examples

### Learning Outcomes:
- [ ] Refreshed Go syntax and best practices
- [ ] Understanding of CLI application patterns
- [ ] Database integration patterns
- [ ] Testing strategies in Go
- [ ] Project organization and structure

---

## 🚀 Ready to Start?

Let's begin with Project 1! I'll guide you through each step, from initializing the Go module to deploying the final application.

**First command**: Let's initialize your first project. Are you ready to start coding?
