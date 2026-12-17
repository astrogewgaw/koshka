package app

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)

// Run the application.
func TheCatMeows() {
	if os.Getenv("KOSHKA_DEBUG") != "" {
		if f, err := tea.LogToFile("koshka.log", "help"); err != nil {
			fmt.Println("Couldn't open a file for logging:", err)
			os.Exit(1)
		} else {
			defer f.Close()
		}
	}

	if _, err := tea.NewProgram(Кошка()).Run(); err != nil {
		fmt.Printf("The cat did not wake up. ERROR: %v", err)
		os.Exit(1)
	}
}
