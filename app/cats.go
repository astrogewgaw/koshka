package app

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

// Run the application.
func TheCatMeows(Debug bool, W Closet) error {
	if Debug {
		f, err := tea.LogToFile("koshka.log", "koshka")
		if err != nil {
			return fmt.Errorf("couldn't open a file for logging: %w", err)
		}
		defer f.Close()
	}

	if _, err := tea.NewProgram(Кошка(W)).Run(); err != nil {
		return fmt.Errorf("the cat did not wake up: %w", err)
	}
	return nil
}
