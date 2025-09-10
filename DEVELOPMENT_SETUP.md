# Development Environment Setup Guide

## 🛠 Essential Tools Installation

### 1. Go Programming Language
```bash
# Check if Go is installed
go version

# If not installed, download from https://golang.org/dl/
# Ensure you have Go 1.21 or later
```

### 2. Docker & Docker Compose
```bash
# Check Docker installation
docker --version
docker-compose --version

# Install if needed from https://docs.docker.com/get-docker/
```

### 3. PostgreSQL (via Docker - Recommended)
```bash
# This will be handled per project, but verify Docker can run PostgreSQL
docker run --name test-postgres -e POSTGRES_PASSWORD=password -d -p 5432:5432 postgres:15
docker stop test-postgres
docker rm test-postgres
```

### 4. AWS CLI (for later projects)
```bash
# Install AWS CLI
pip install awscli
# or
curl "https://awscli.amazonaws.com/AWSCLIV2.pkg" -o "AWSCLIV2.pkg"
sudo installer -pkg AWSCLIV2.pkg -target /

# Configure with your AWS credentials (for later projects)
aws configure
```

### 5. Terraform (for infrastructure projects)
```bash
# Install Terraform
brew install terraform
# or download from https://www.terraform.io/downloads

terraform --version
```

---

## 🧰 Go Development Tools

### Essential Go Tools
```bash
# Install Go development tools
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install github.com/golang/mock/mockgen@latest
go install github.com/swaggo/swag/cmd/swag@latest
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Verify installations
golangci-lint --version
mockgen --version
swag --version
migrate --version
```

### VS Code Extensions (Recommended)
1. **Go** (by Google)
2. **Docker** (by Microsoft)
3. **PostgreSQL** (by Chris Kolkman)
4. **REST Client** (by Huachao Mao)
5. **GitLens** (by GitKraken)
6. **YAML** (by Red Hat)
7. **Terraform** (by HashiCorp)

---

## 📁 Project Organization Standards

### Directory Structure Template
Each project follows this structure:
```
project-name/
├── cmd/                    # CLI commands and main entry points
├── internal/              # Private application code
│   ├── config/           # Configuration management
│   ├── database/         # Database connections and setup
│   ├── handlers/         # HTTP/gRPC handlers
│   ├── models/           # Data models and structs
│   ├── repository/       # Data access layer
│   ├── service/          # Business logic layer
│   └── utils/            # Utility functions
├── pkg/                   # Public library code (if any)
├── migrations/            # Database migrations
├── tests/                # Test files and test data
├── scripts/              # Build and deployment scripts
├── docker/               # Docker-related files
├── docs/                 # Documentation
├── .env.example          # Environment variables template
├── .gitignore           # Git ignore file
├── docker-compose.yml    # Local development setup
├── Dockerfile           # Container definition
├── Makefile             # Build automation
├── go.mod               # Go module definition
├── go.sum               # Go module checksums
├── main.go              # Application entry point
└── README.md            # Project documentation
```

---

## 🔧 Development Workflow

### Daily Development Cycle
1. **Start**: Review daily goals and plan implementation
2. **Code**: Implement features with tests
3. **Test**: Run tests and ensure quality
4. **Commit**: Make clean, documented commits
5. **Deploy**: Test deployment (when applicable)

### Git Workflow
```bash
# Create feature branch
git checkout -b feature/task-management

# Make commits with clear messages
git commit -m "feat: add task creation with validation"

# Push and create pull request (for portfolio)
git push origin feature/task-management
```

### Testing Strategy
- **Unit Tests**: Test individual functions and methods
- **Integration Tests**: Test component interactions
- **End-to-End Tests**: Test complete workflows
- **Coverage Goal**: Maintain >80% test coverage

---

## 📊 Quality Assurance Tools

### Code Quality
```bash
# Lint your code
golangci-lint run

# Format your code
gofmt -w .
go mod tidy

# Run tests with coverage
go test -v -cover ./...
go test -v -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Pre-commit Checklist
- [ ] Code is formatted (`gofmt`)
- [ ] No linting errors (`golangci-lint`)
- [ ] All tests pass (`go test`)
- [ ] Documentation is updated
- [ ] Environment variables are documented

---

## 🐳 Docker Development

### Standard Dockerfile Template
```dockerfile
# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main .

# Runtime stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
CMD ["./main"]
```

### Docker Compose for Development
```yaml
version: '3.8'
services:
  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=postgres://user:password@db:5432/dbname
    depends_on:
      - db
  
  db:
    image: postgres:15
    environment:
      - POSTGRES_USER=user
      - POSTGRES_PASSWORD=password
      - POSTGRES_DB=dbname
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data

volumes:
  postgres_data:
```

---

## 🚀 Deployment Preparation

### AWS Setup (for cloud projects)
```bash
# Configure AWS credentials
aws configure

# Test AWS connection
aws sts get-caller-identity

# Set up Terraform (for infrastructure projects)
terraform init
terraform plan
```

### Environment Variables Management
Create `.env.example` for each project:
```bash
# Database
DATABASE_URL=postgres://user:password@localhost:5432/dbname

# Server
PORT=8080
ENV=development

# AWS (when needed)
AWS_REGION=us-west-2
AWS_ACCESS_KEY_ID=your-key-id
AWS_SECRET_ACCESS_KEY=your-secret-key

# External Services
REDIS_URL=redis://localhost:6379
```

---

## 📋 Project Checklist Template

### Before Starting Each Project:
- [ ] Read project specification thoroughly
- [ ] Set up directory structure
- [ ] Initialize Go module
- [ ] Create initial documentation
- [ ] Set up development environment
- [ ] Create GitHub repository

### During Development:
- [ ] Write tests alongside code
- [ ] Make frequent, small commits
- [ ] Update documentation as you build
- [ ] Test in Docker environment
- [ ] Monitor code coverage

### Before Completing Each Project:
- [ ] All features implemented and tested
- [ ] Documentation complete
- [ ] Docker build successful
- [ ] Code passes all quality checks
- [ ] Deployed (when applicable)
- [ ] README with setup instructions
- [ ] Demo video or screenshots

---

## 🎯 Success Metrics

### Weekly Goals:
- [ ] Complete one project per week
- [ ] Maintain >80% test coverage
- [ ] All code passes linting
- [ ] Documentation is complete
- [ ] Project is containerized
- [ ] GitHub repository is professional

### Monthly Goals:
- [ ] 4 complete, deployable projects
- [ ] Technical blog posts written
- [ ] LinkedIn presence updated
- [ ] Network connections made
- [ ] Skills assessment progress

---

## 🚀 You're All Set!

Your development environment is now ready for the 3-month Go microservices journey. 

**Next Step**: Navigate to `01-cli-task-manager` and start with your first project!

```bash
cd /Users/basit/projects/learning-go/01-cli-task-manager
```

Let's build something amazing! 🚀
