# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Initial release of CLITASK - CLI Task Management System
- Todo management functionality
  - Add, list, complete, update, and delete todos
  - Priority levels (1-5)
  - Tag support for categorization
  - Due date tracking
  - Smart filtering and sorting
- Habit tracking functionality  
  - Create and manage daily/weekly/monthly habits
  - Track completions and streaks
  - Statistics and progress visualization
  - Calendar view for habit history
- Export functionality
  - Export todos and habits to JSON, CSV, and Markdown formats
  - Generate statistics reports
  - Customizable date ranges for exports
- Storage system
  - JSON-based local storage
  - Automatic data persistence
  - Configurable data directory
- Configuration management
  - User preferences via config file
  - Environment variable support
  - Sensible defaults
- Terminal UI features
  - Colored output for better readability
  - Unicode symbols for visual feedback
  - Interactive prompts for confirmations
  - JSON output mode for scripting
- Testing infrastructure
  - Comprehensive unit tests
  - Table-driven test patterns
  - Mock implementations for testing
  - Test coverage reporting
- Development tools
  - PowerShell test script for Windows
  - Makefile for Unix-like systems
  - Docker support for containerization
  - GitHub Actions CI/CD pipeline

### Security
- Non-root user in Docker container
- Safe file operations with proper error handling
- Input validation for all user inputs

## [1.0.0] - TBD

### Added
- First stable release
- Complete documentation
- Example usage scripts
- Installation guides for multiple platforms

## Version Guidelines

### Version Format
- MAJOR.MINOR.PATCH
- MAJOR: Incompatible API changes
- MINOR: New functionality in a backwards compatible manner
- PATCH: Backwards compatible bug fixes

### Pre-release versions
- Alpha: X.Y.Z-alpha.N (feature incomplete)
- Beta: X.Y.Z-beta.N (feature complete, testing)
- RC: X.Y.Z-rc.N (release candidate)

---

## Commit Message Format

This project follows the [Conventional Commits](https://www.conventionalcommits.org/) specification:

- `feat:` New feature
- `fix:` Bug fix
- `docs:` Documentation changes
- `style:` Code style changes (formatting, etc.)
- `refactor:` Code refactoring
- `perf:` Performance improvements
- `test:` Test additions or fixes
- `build:` Build system changes
- `ci:` CI/CD changes
- `chore:` Other changes that don't modify src or test files

Example:
```
feat(todo): add support for recurring tasks

- Implement recurring task creation
- Add recurrence patterns (daily, weekly, monthly)
- Update list view to show recurrence indicators

Closes #123
```
