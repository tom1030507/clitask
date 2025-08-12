@echo off
REM CLITASK Quick Start Script for Windows
REM This script helps you get started with CLITASK immediately

echo ====================================
echo CLITASK - Quick Start Setup
echo ====================================
echo.

REM Check if Go is installed
where go >nul 2>nul
if %errorlevel% neq 0 (
    echo [ERROR] Go is not installed or not in PATH
    echo Please install Go from https://golang.org/dl/
    pause
    exit /b 1
)

echo [1/4] Building CLITASK...
go build -o clitask.exe ./cmd/clitask
if %errorlevel% neq 0 (
    echo [ERROR] Build failed
    pause
    exit /b 1
)

echo [2/4] Running tests...
go test ./... >nul 2>nul
if %errorlevel% equ 0 (
    echo       Tests passed!
) else (
    echo       Some tests failed, but continuing...
)

echo [3/4] Creating sample data...
echo.

REM Add some sample todos
clitask.exe todo add "Welcome to CLITASK!" --priority 5 --tags intro
clitask.exe todo add "Read the documentation" --priority 3 --tags learning
clitask.exe todo add "Try adding your own todos" --priority 2 --tags tutorial
clitask.exe todo add "Explore habit tracking" --priority 2 --tags tutorial

REM Add some sample habits
clitask.exe habit add "Daily standup" --desc "Attend team meeting" --target "5/w" --tags work
clitask.exe habit add "Exercise" --desc "30 minutes workout" --target "3/w" --tags health
clitask.exe habit add "Learn Go" --desc "Study Go programming" --target "1/d" --tags development

echo [4/4] Setup complete!
echo.
echo ====================================
echo QUICK START COMMANDS
echo ====================================
echo.
echo Todo Commands:
echo   clitask todo list                - List all todos
echo   clitask todo add "task"          - Add a new todo
echo   clitask todo complete [id]       - Complete a todo
echo   clitask todo --help              - See all todo commands
echo.
echo Habit Commands:
echo   clitask habit list               - List all habits
echo   clitask habit check [id]         - Check off a habit
echo   clitask habit stats [id]         - View habit statistics
echo   clitask habit --help             - See all habit commands
echo.
echo ====================================
echo.
echo Try this now:
echo   clitask todo list
echo.
echo For full documentation, see README.md
echo.
pause
