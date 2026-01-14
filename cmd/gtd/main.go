package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/sithuaung/gtd/internal/repository/sqlite"
	"github.com/sithuaung/gtd/internal/ui"
	"github.com/sithuaung/gtd/internal/usecase"
)

func main() {
	// Get database path
	dbPath, err := getDBPath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Initialize repository
	repo, err := sqlite.NewTaskRepository(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing database: %v\n", err)
		os.Exit(1)
	}
	defer repo.Close()

	// Initialize usecase
	taskUsecase := usecase.NewTaskUsecase(repo)

	// Create the Bubbletea model
	model := ui.NewModel(taskUsecase)

	// Create the Bubbletea program
	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	// Run the program
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}

func getDBPath() (string, error) {
	// Use XDG_DATA_HOME or fallback to ~/.local/share
	dataDir := os.Getenv("XDG_DATA_HOME")
	if dataDir == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get home directory: %w", err)
		}
		dataDir = filepath.Join(homeDir, ".local", "share")
	}

	// Create gtd directory
	gtdDir := filepath.Join(dataDir, "gtd")
	dbPath := filepath.Join(gtdDir, "tasks.db")

	return dbPath, nil
}
