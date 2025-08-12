#!/bin/bash

# CLITASK Usage Examples
# This script demonstrates all the features of CLITASK

echo "==================================="
echo "CLITASK - Command Line Task Manager"
echo "==================================="
echo ""

# Build the application first
echo "Building CLITASK..."
go build -o clitask ./cmd/clitask

# Todo Management Examples
echo ""
echo "📝 TODO MANAGEMENT EXAMPLES"
echo "============================"

echo ""
echo "1. Adding todos:"
./clitask todo add "Buy groceries" --priority 3 --tags shopping,urgent
./clitask todo add "Complete project report" --priority 5 --due "2024-12-31"
./clitask todo add "Call dentist" --priority 2 --tags health
./clitask todo add "Read Go programming book" --priority 1 --tags learning,development

echo ""
echo "2. Listing todos:"
./clitask todo list
./clitask todo list --status pending
./clitask todo list --priority 3
./clitask todo list --tag shopping

echo ""
echo "3. Completing todos:"
./clitask todo complete 1
./clitask todo complete 2

echo ""
echo "4. Updating todos:"
./clitask todo update 3 --text "Call dentist for appointment" --priority 4

echo ""
echo "5. Deleting todos:"
./clitask todo delete 4 --force

echo ""
echo "6. Clearing completed todos:"
./clitask todo clear --done

echo ""
echo "7. Exporting todos:"
./clitask todo export --format json --out todos.json
./clitask todo export --format csv --out todos.csv

# Habit Tracking Examples
echo ""
echo ""
echo "🎯 HABIT TRACKING EXAMPLES"
echo "==========================="

echo ""
echo "1. Adding habits:"
./clitask habit add "Exercise" --desc "Daily workout routine" --target "1/d" --tags health,fitness
./clitask habit add "Read" --desc "Read for 30 minutes" --target "7/w" --tags learning
./clitask habit add "Meditate" --desc "Morning meditation" --target "5/w" --tags mindfulness,health
./clitask habit add "Water intake" --desc "Drink 8 glasses of water" --target "1/d" --tags health

echo ""
echo "2. Listing habits:"
./clitask habit list

echo ""
echo "3. Checking habits:"
./clitask habit check 1
./clitask habit check 2 --count 2
./clitask habit check 3 --date "2024-01-01"

echo ""
echo "4. Viewing habit statistics:"
./clitask habit stats 1
./clitask habit stats 1 --range 30d
./clitask habit stats 1 --calendar
./clitask habit stats 1 --streaks

echo ""
echo "5. Updating habits:"
./clitask habit update 2 --target "5/w" --desc "Read for 45 minutes"

echo ""
echo "6. Exporting habits:"
./clitask habit export --format json --out habits.json
./clitask habit export --format csv --out habits.csv
./clitask habit export --stats --range 30d --out habit_stats.csv

# Configuration Examples
echo ""
echo ""
echo "⚙️ CONFIGURATION EXAMPLES"
echo "=========================="

echo ""
echo "1. View version:"
./clitask version

echo ""
echo "2. Get help:"
./clitask --help
./clitask todo --help
./clitask habit --help

echo ""
echo "3. JSON output mode:"
./clitask todo list --json
./clitask habit list --json

echo ""
echo "4. Quiet mode:"
./clitask todo add "Silent task" --quiet
./clitask habit check 1 --quiet

# Advanced Usage
echo ""
echo ""
echo "🚀 ADVANCED USAGE"
echo "================="

echo ""
echo "1. Batch operations with scripts:"
cat << 'EOF' > batch_todos.txt
Study for exam
Prepare presentation
Review code changes
Update documentation
EOF

while IFS= read -r task; do
    ./clitask todo add "$task" --quiet
done < batch_todos.txt

echo ""
echo "2. Using with other tools:"
echo "Todos due today:"
./clitask todo list --json | jq '.[] | select(.due_date == "2024-01-15")'

echo ""
echo "3. Creating aliases (add to .bashrc/.zshrc):"
echo "alias t='./clitask todo'"
echo "alias h='./clitask habit'"
echo "alias tl='./clitask todo list'"
echo "alias ta='./clitask todo add'"
echo "alias tc='./clitask todo complete'"

echo ""
echo ""
echo "==================================="
echo "✅ EXAMPLES COMPLETED"
echo "==================================="
echo ""
echo "For more information:"
echo "- Read the README.md"
echo "- Check TESTING.md for testing guide"
echo "- See CONTRIBUTING.md to contribute"
echo ""
echo "Happy task managing! 🎉"
