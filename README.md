# clitask - CLI Task and Habit Tracker

A powerful and efficient command-line tool for managing todos and tracking habits, built with Go.

## Features

- **Todo Management**
  - Add, list, update, complete, and delete todos
  - Set priorities (1-5) and due dates
  - Tag organization
  - Filter by status, tags, date ranges
  - Batch operations (clear completed/old todos)
  
- **Habit Tracking**
  - Create daily, weekly, or monthly habit targets
  - Check/uncheck habit completions
  - Track streaks (current and best)
  - View completion statistics and calendar visualization
  - Support for multiple completions per day

- **Flexible Storage**
  - JSON file storage (default)
  - SQLite support (planned)
  - Atomic file operations for data integrity
  - Thread-safe concurrent access

- **User Experience**
  - Colored terminal output
  - Table and JSON output formats
  - Configuration via file, environment variables, or flags
  - Cross-platform support (Windows, macOS, Linux)

## Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/tom1030507/clitask.git
cd clitask

# Build the binary
go build -o clitask ./cmd/clitask

# Or install directly
go install github.com/tom1030507/clitask/cmd/clitask@latest
```

### Binary Releases

Download pre-built binaries from the [releases page](https://github.com/tom1030507/clitask/releases).

## Quick Start

```bash
# Initialize clitask (creates config and data directories)
clitask init

# Add your first todo
clitask todo add "Write documentation" --priority 1 --tag work

# Add a daily habit
clitask habit add "Exercise" --target 1/d --tag health

# List todos
clitask todo list

# List habits
clitask habit list
```

## Usage

### Todo Commands

#### Add a todo
```bash
clitask todo add "Task description" [flags]

# Examples
clitask todo add "Review pull request" --priority 2 --tag dev
clitask todo add "Pay bills" --due 2025-08-31 --tag finance
clitask todo add "Meeting prep" --priority 1 --tag work,urgent
```

#### List todos
```bash
clitask todo list [flags]

# Examples
clitask todo list                      # Show pending todos
clitask todo list --all               # Show all todos
clitask todo list --done              # Show completed todos
clitask todo list --tag work          # Filter by tag
clitask todo list --after 2025-08-01  # Filter by date
clitask todo list --json              # Output as JSON
```

#### Update a todo
```bash
clitask todo update [id] [flags]

# Examples
clitask todo update 123 --text "Updated description"
clitask todo update 123 --priority 1
clitask todo update 123 --due 2025-08-20
clitask todo update 123 --tag add:urgent,del:low
```

#### Complete/Uncomplete todos
```bash
clitask todo done [id]      # Mark as complete
clitask todo undone [id]    # Mark as incomplete
```

#### Delete a todo
```bash
clitask todo delete [id] [--force]
```

#### Clear todos
```bash
clitask todo clear --done                    # Clear completed todos
clitask todo clear --before 2025-01-01      # Clear old todos
```

### Habit Commands

#### Add a habit
```bash
clitask habit add "Habit name" [flags]

# Examples
clitask habit add "Read" --target 30/d --tag learning
clitask habit add "Exercise" --target 5/w --desc "30 minutes minimum"
clitask habit add "Meditate" --target 1/d --tag health,mindfulness
```

Target format: `N/period` where period is:
- `d` or `daily` - Daily target
- `w` or `weekly` - Weekly target  
- `m` or `monthly` - Monthly target

#### List habits
```bash
clitask habit list [--json]
```

#### Check/Uncheck habits
```bash
# Mark habit as done (today by default)
clitask habit check "Exercise"
clitask habit check 123  # Using habit ID

# Mark for specific date
clitask habit check "Exercise" --date 2025-08-10

# Mark multiple completions
clitask habit check "Exercise" --count 2

# Uncheck habit
clitask habit uncheck "Exercise" --date 2025-08-10
```

#### View habit statistics
```bash
clitask habit stats "Exercise" [flags]

# Examples
clitask habit stats "Exercise" --range 30d --calendar
clitask habit stats 123 --range 12w --json
```

#### Update a habit
```bash
clitask habit update [id] [flags]

# Examples
clitask habit update 123 --name "Daily Exercise"
clitask habit update 123 --target 7/w
clitask habit update 123 --desc "New description"
```

#### Delete a habit
```bash
clitask habit delete [id] [--force]
```

## Configuration

### Configuration File

Create `~/.clitask.yaml`:

```yaml
data_dir: ~/my-tasks        # Custom data directory
db: json                     # Storage type (json or sqlite)
timezone: America/New_York   # Timezone for dates
output: table               # Default output format
no_color: false             # Disable colored output
```

### Environment Variables

```bash
export CLITASK_DATA_DIR=~/my-tasks
export CLITASK_DB=json
export CLITASK_TZ=America/New_York
export CLITASK_OUTPUT=table
export CLITASK_NO_COLOR=false
```

### Command-line Flags

Global flags available for all commands:

```bash
--config string     Config file path
--data-dir string   Data directory
--db string         Database type (json or sqlite)
--tz string         Timezone
--output string     Output format (table or json)
--no-color          Disable colored output
--quiet             Suppress non-error output
```

Priority: Flags > Environment Variables > Config File > Defaults

## Data Storage

### Default Location

- **Windows**: `%USERPROFILE%\.clitask\`
- **macOS/Linux**: `~/.clitask/`

### Files

- `todos.json` - Todo items
- `habits.json` - Habits and completion logs
- `.clitask.yaml` - Configuration (in home directory)

### Backup

To backup your data, simply copy the data directory:

```bash
cp -r ~/.clitask ~/clitask-backup-$(date +%Y%m%d)
```

## Examples

### Daily Workflow

```bash
# Morning routine
clitask todo list                    # Review today's tasks
clitask habit list                   # Check habits status

# During the day
clitask todo done 123                # Complete tasks
clitask habit check "Water"          # Track habit completion

# End of day
clitask todo list --done             # Review completed
clitask habit stats "Exercise" --range 7d  # Check weekly progress
```

### Project Management

```bash
# Add project tasks
clitask todo add "Design database schema" --tag project-x --priority 1
clitask todo add "Write unit tests" --tag project-x --priority 2
clitask todo add "Update documentation" --tag project-x --priority 3

# View project tasks
clitask todo list --tag project-x

# Complete and clear
clitask todo done 123
clitask todo clear --done --tag project-x
```

### Habit Building

```bash
# Set up morning routine
clitask habit add "Morning meditation" --target 1/d --tag morning
clitask habit add "Exercise" --target 5/w --tag health
clitask habit add "Journal" --target 1/d --tag morning

# Track progress
clitask habit check "Morning meditation"
clitask habit check "Exercise"

# Weekly review
clitask habit stats "Exercise" --range 7d --calendar
```

## Development

### Project Structure

```
clitask/
├── cmd/clitask/       # CLI commands
├── internal/
│   ├── todo/          # Todo business logic
│   ├── habit/         # Habit business logic
│   ├── storage/       # Storage implementations
│   ├── config/        # Configuration management
│   └── ui/            # Terminal UI utilities
├── go.mod
└── go.sum
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/todo -v
go test ./internal/habit -v
go test ./internal/storage -v
```

### Building

```bash
# Build for current platform
go build -o clitask ./cmd/clitask

# Cross-compile
GOOS=windows GOARCH=amd64 go build -o clitask.exe ./cmd/clitask
GOOS=darwin GOARCH=amd64 go build -o clitask-mac ./cmd/clitask
GOOS=linux GOARCH=amd64 go build -o clitask-linux ./cmd/clitask
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## Roadmap

- [ ] SQLite storage backend
- [ ] Export/import functionality (CSV, JSON)
- [ ] Recurring todos
- [ ] Todo templates
- [ ] Habit reminders/notifications
- [ ] Statistics dashboard
- [ ] Web UI (optional)
- [ ] Mobile sync
- [ ] Encryption for sensitive data

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built with [Cobra](https://github.com/spf13/cobra) for CLI structure
- Configuration management via [Viper](https://github.com/spf13/viper)
- Table rendering with [tablewriter](https://github.com/olekukonko/tablewriter)
- Colored output using [color](https://github.com/fatih/color)

## Support

For issues, questions, or suggestions, please open an issue on [GitHub](https://github.com/tom1030507/clitask/issues).
