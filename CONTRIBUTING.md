# Contributing to CLITASK

Thank you for your interest in contributing to CLITASK! We welcome contributions from everyone.

## Table of Contents

1. [Code of Conduct](#code-of-conduct)
2. [Getting Started](#getting-started)
3. [How to Contribute](#how-to-contribute)
4. [Development Setup](#development-setup)
5. [Coding Standards](#coding-standards)
6. [Testing](#testing)
7. [Pull Request Process](#pull-request-process)
8. [Issue Guidelines](#issue-guidelines)

## Code of Conduct

By participating in this project, you agree to abide by our Code of Conduct:

- Be respectful and inclusive
- Welcome newcomers and help them get started
- Focus on constructive criticism
- Accept feedback gracefully
- Prioritize the community's best interests

## Getting Started

1. Fork the repository
2. Clone your fork:
   ```bash
   git clone https://github.com/YOUR_USERNAME/clitask.git
   cd clitask
   ```
3. Add upstream remote:
   ```bash
   git remote add upstream https://github.com/clitask/clitask.git
   ```
4. Create a new branch:
   ```bash
   git checkout -b feature/your-feature-name
   ```

## How to Contribute

### Reporting Bugs

Before creating a bug report, please check existing issues. When creating a bug report, include:

- Clear and descriptive title
- Steps to reproduce the issue
- Expected behavior
- Actual behavior
- System information (OS, Go version)
- Relevant logs or error messages

### Suggesting Features

Feature requests are welcome! Please provide:

- Clear use case explanation
- Proposed solution
- Alternative solutions considered
- Potential implementation approach

### Submitting Code

1. **Small changes**: Direct PR for typos, documentation fixes
2. **Large changes**: Open an issue first to discuss
3. **New features**: Discuss in an issue before implementation

## Development Setup

### Prerequisites

- Go 1.20 or later
- Git
- Make (optional, for Makefile commands)
- Docker (optional, for containerized testing)

### Setup Steps

1. Install dependencies:
   ```bash
   go mod download
   ```

2. Build the project:
   ```bash
   go build -o clitask ./cmd/clitask
   ```

3. Run tests:
   ```bash
   go test ./...
   ```

4. Run with coverage:
   ```bash
   go test -cover ./...
   ```

### Development Commands

```bash
# Build
make build

# Test
make test

# Test with coverage
make test-coverage

# Lint (requires golangci-lint)
golangci-lint run

# Format code
go fmt ./...

# Vet code
go vet ./...
```

## Coding Standards

### Go Code Style

- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Use `gofmt` for formatting
- Use `golint` for linting
- Keep functions small and focused
- Write clear, self-documenting code

### Naming Conventions

- Use camelCase for variables and functions
- Use PascalCase for exported types and functions
- Use descriptive names (avoid single letters except for indices)
- Prefix interfaces with 'I' only when necessary for clarity

### Comments

- Write comments for all exported functions
- Use complete sentences in comments
- Include examples in documentation when helpful
- Keep comments up-to-date with code changes

Example:
```go
// Add creates a new todo item with the specified text and options.
// It returns the created todo's ID and any error encountered.
func (s *Service) Add(text string, tags []string, priority int, dueDate *time.Time) (uint64, error) {
    // Implementation
}
```

### Error Handling

- Always check and handle errors
- Wrap errors with context using `fmt.Errorf`
- Create custom error types when appropriate
- Return early on errors

Example:
```go
if err != nil {
    return fmt.Errorf("failed to load todos: %w", err)
}
```

## Testing

### Writing Tests

- Write tests for all new functionality
- Maintain or improve code coverage
- Use table-driven tests for multiple scenarios
- Create meaningful test names

Example:
```go
func TestService_Add(t *testing.T) {
    tests := []struct {
        name    string
        text    string
        wantErr bool
    }{
        {
            name:    "valid todo",
            text:    "Buy groceries",
            wantErr: false,
        },
        {
            name:    "empty text",
            text:    "",
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Test implementation
        })
    }
}
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests for specific package
go test ./internal/todo

# Run with verbose output
go test -v ./...

# Run with coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Pull Request Process

### Before Submitting

1. **Update your branch**:
   ```bash
   git fetch upstream
   git rebase upstream/main
   ```

2. **Run tests**:
   ```bash
   go test ./...
   ```

3. **Check formatting**:
   ```bash
   go fmt ./...
   go vet ./...
   ```

4. **Update documentation** if needed

### PR Guidelines

- **Title**: Use conventional commit format (e.g., `feat: add export to PDF`)
- **Description**: 
  - Explain what changes you made
  - Explain why you made them
  - Reference related issues
  - Include screenshots for UI changes
- **Size**: Keep PRs small and focused
- **Tests**: Include tests for new functionality
- **Documentation**: Update relevant documentation

### PR Template

```markdown
## Description
Brief description of changes

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

## Testing
- [ ] Tests pass locally
- [ ] New tests added
- [ ] Coverage maintained/improved

## Checklist
- [ ] Code follows project style
- [ ] Self-review completed
- [ ] Documentation updated
- [ ] No new warnings

## Related Issues
Fixes #(issue number)
```

### Review Process

1. Automated checks must pass
2. At least one maintainer review required
3. Address review feedback
4. Squash commits if requested
5. Maintainer will merge when ready

## Issue Guidelines

### Creating Issues

Use issue templates when available:

- **Bug Report**: For reporting bugs
- **Feature Request**: For suggesting new features
- **Question**: For asking questions

### Issue Labels

- `bug`: Something isn't working
- `enhancement`: New feature or request
- `documentation`: Documentation improvements
- `good first issue`: Good for newcomers
- `help wanted`: Extra attention needed
- `question`: Further information requested
- `wontfix`: This will not be worked on

## Community

### Getting Help

- Check documentation first
- Search existing issues
- Ask in discussions
- Be patient and respectful

### Helping Others

- Answer questions in issues
- Review pull requests
- Improve documentation
- Share your use cases

## Recognition

Contributors will be recognized in:
- GitHub contributors page
- Release notes
- Project documentation

Thank you for contributing to CLITASK! 🎉
