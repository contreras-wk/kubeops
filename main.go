package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)

func main() {
	if err := run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}

func run() error {
	k, err := New()
	if err != nil {
		return err
	}

	contextos, _, err := k.ListarContextos()
	if err != nil {
		return err
	}

	if _, err := tea.NewProgram(nuevoModelo(k, contextos)).Run(); err != nil {
		return fmt.Errorf("construir la vista: %w", err)
	}
	return nil
}
