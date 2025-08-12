# PowerShell script for running tests on Windows

param(
    [string]$Command = "test"
)

function Show-Menu {
    Write-Host "================================" -ForegroundColor Cyan
    Write-Host "   CLITASK TEST RUNNER" -ForegroundColor Yellow
    Write-Host "================================" -ForegroundColor Cyan
    Write-Host ""
    Write-Host "1. Run all tests" -ForegroundColor Green
    Write-Host "2. Run tests with coverage" -ForegroundColor Green
    Write-Host "3. Generate HTML coverage report" -ForegroundColor Green
    Write-Host "4. Test TODO module" -ForegroundColor Green
    Write-Host "5. Test HABIT module" -ForegroundColor Green
    Write-Host "6. Test STORAGE module" -ForegroundColor Green
    Write-Host "7. Run benchmarks" -ForegroundColor Green
    Write-Host "8. Check code quality (fmt, vet)" -ForegroundColor Green
    Write-Host "9. Exit" -ForegroundColor Red
    Write-Host ""
}

function Run-AllTests {
    Write-Host "Running all tests..." -ForegroundColor Yellow
    go test -v ./...
}

function Run-TestsWithCoverage {
    Write-Host "Running tests with coverage..." -ForegroundColor Yellow
    go test -v -cover ./...
}

function Generate-CoverageReport {
    Write-Host "Generating coverage report..." -ForegroundColor Yellow
    
    # Create coverage profile for each package and merge
    go test -coverprofile=todo.out ./internal/todo
    go test -coverprofile=habit.out ./internal/habit  
    go test -coverprofile=storage.out ./internal/storage
    
    if ($LASTEXITCODE -eq 0) {
        # Generate HTML report
        go tool cover -html=coverage.out -o coverage.html
        Write-Host "Coverage report generated: coverage.html" -ForegroundColor Green
        
        # Open in browser
        Start-Process coverage.html
    } else {
        Write-Host "Failed to generate coverage report" -ForegroundColor Red
    }
}

function Test-Module {
    param([string]$Module)
    
    Write-Host "Testing $Module module..." -ForegroundColor Yellow
    go test -v -cover ./internal/$Module
}

function Run-Benchmarks {
    Write-Host "Running benchmarks..." -ForegroundColor Yellow
    go test -bench=. -benchmem ./...
}

function Check-CodeQuality {
    Write-Host "Checking code format..." -ForegroundColor Yellow
    go fmt ./...
    
    Write-Host "Running go vet..." -ForegroundColor Yellow
    go vet ./...
    
    Write-Host "Code quality check complete!" -ForegroundColor Green
}

# Main execution
if ($Command -eq "menu") {
    do {
        Show-Menu
        $choice = Read-Host "Select an option"
        
        switch ($choice) {
            "1" { Run-AllTests }
            "2" { Run-TestsWithCoverage }
            "3" { Generate-CoverageReport }
            "4" { Test-Module -Module "todo" }
            "5" { Test-Module -Module "habit" }
            "6" { Test-Module -Module "storage" }
            "7" { Run-Benchmarks }
            "8" { Check-CodeQuality }
            "9" { 
                Write-Host "Goodbye!" -ForegroundColor Cyan
                exit 
            }
            default { 
                Write-Host "Invalid option. Please try again." -ForegroundColor Red 
            }
        }
        
        if ($choice -ne "9") {
            Write-Host ""
            Write-Host "Press any key to continue..."
            $null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")
            Clear-Host
        }
    } while ($choice -ne "9")
} else {
    # Run specific command
    switch ($Command) {
        "test" { Run-AllTests }
        "coverage" { Run-TestsWithCoverage }
        "report" { Generate-CoverageReport }
        "todo" { Test-Module -Module "todo" }
        "habit" { Test-Module -Module "habit" }
        "storage" { Test-Module -Module "storage" }
        "bench" { Run-Benchmarks }
        "check" { Check-CodeQuality }
        default { 
            Write-Host "Usage: .\test.ps1 [test|coverage|report|todo|habit|storage|bench|check|menu]" -ForegroundColor Yellow
            Write-Host "Or run '.\test.ps1 menu' for interactive mode" -ForegroundColor Yellow
        }
    }
}
