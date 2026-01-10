package main

import (
	"fmt"
	"os"

	"github.com/clearlysid/dots/internal/app"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: dots <folder>")
		os.Exit(1)
	}

	rootPath := os.Args[1]

	// Verify path exists and is a directory
	info, err := os.Stat(rootPath)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Println("Error: path must be a directory")
		os.Exit(1)
	}

	p := tea.NewProgram(
		app.New(rootPath),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}
