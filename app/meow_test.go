package app

import (
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestMain(M *testing.M) {
	// The cat still looks for its food bowl relative to the repo root.
	if err := os.Chdir(".."); err != nil {
		panic(err)
	}
	os.Exit(M.Run())
}

// Poke the cat with a message, and run whatever command it hands back.
func Poke(T *testing.T, C Cat, Msg tea.Msg) Cat {
	T.Helper()
	Model, Cmd := C.Update(Msg)
	C = Model.(Cat)
	for _, Next := range Unbatch(Cmd) {
		if Next == nil {
			continue
		}
		switch Out := Next().(type) {
		case SearchMsg:
			Model, _ = C.Update(Out)
			C = Model.(Cat)
		}
	}
	return C
}

// Unbatch flattens nested batched commands, skipping blinking cursors.
func Unbatch(Cmd tea.Cmd) []tea.Cmd {
	if Cmd == nil {
		return nil
	}
	var Cmds []tea.Cmd
	if Batch, ok := Cmd().(tea.BatchMsg); ok {
		for _, Inner := range Batch {
			Cmds = append(Cmds, Unbatch(Inner)...)
		}
		return Cmds
	}
	return []tea.Cmd{Cmd}
}

func Press(Code rune, Mod tea.KeyMod) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: Code, Mod: Mod}
}

func Type(T *testing.T, C Cat, Text string) Cat {
	for _, R := range Text {
		C = Poke(T, C, tea.KeyPressMsg{Code: R, Text: string(R)})
	}
	return C
}

func Screen(C Cat) string { return ansi.Strip(C.View().Content) }

func Awake(T *testing.T) Cat {
	T.Helper()
	return Poke(T, Кошка(), tea.WindowSizeMsg{Width: 120, Height: 40})
}

func TestTheCatStretchesBeforeSizing(T *testing.T) {
	if !strings.Contains(Screen(Кошка()), "stretching") {
		T.Fatal("an unsized cat should still be stretching")
	}
}

func TestTheCatWakesUp(T *testing.T) {
	C := Awake(T)
	V := C.View()
	if !V.AltScreen {
		T.Error("the cat should hide in the alt screen")
	}
	S := Screen(C)
	for _, Want := range []string{"Кошка", "J0002+6216", "Browsing"} {
		if !strings.Contains(S, Want) {
			T.Errorf("screen is missing %q", Want)
		}
	}
	if Lines := strings.Count(S, "\n") + 1; Lines > 40 {
		T.Errorf("the cat is too long: %d lines in a 40-line terminal", Lines)
	}
}

func TestTheCatSearches(T *testing.T) {
	C := Awake(T)
	C = Poke(T, C, Press('f', tea.ModCtrl))
	if C.Mood != Searching {
		T.Fatal("Ctrl+F should put the cat in a searching mood")
	}
	C = Type(T, C, "J0437")
	S := Screen(C)
	if !strings.Contains(S, "J0437-4715") {
		T.Error("search for J0437 should find J0437-4715")
	}
	if strings.Contains(S, "J0002+6216") {
		T.Error("search for J0437 should hide J0002+6216")
	}

	C = Poke(T, C, Press(tea.KeyEscape, 0))
	if C.Mood != Browsing {
		T.Fatal("Esc should calm the cat back to browsing")
	}
	if !strings.Contains(Screen(C), "J0002+6216") {
		T.Error("cancelling the search should bring every pulsar back")
	}
}

func TestTheCatTurnsPages(T *testing.T) {
	C := Awake(T)
	if C.Table.CurrentPage() != 1 {
		T.Fatalf("the cat should start on page 1, not %d", C.Table.CurrentPage())
	}
	C = Poke(T, C, Press(tea.KeyRight, 0))
	if C.Table.CurrentPage() != 2 {
		T.Errorf("→ should go to the next page, got page %d", C.Table.CurrentPage())
	}
	C = Poke(T, C, Press(tea.KeyLeft, 0))
	if C.Table.CurrentPage() != 1 {
		T.Errorf("← should go back a page, got page %d", C.Table.CurrentPage())
	}
}
