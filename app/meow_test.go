package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	lip "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/evertras/bubble-table/table"
)

func TestMain(M *testing.M) {
	// Keep the test cat's den away from the real one.
	Den, err := os.MkdirTemp("", "koshka-den-*")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_CACHE_HOME", Den)
	Code := M.Run()
	os.RemoveAll(Den)
	os.Exit(Code)
}

// Poke the cat with a message, and run whatever command it hands back.
func Poke(T *testing.T, C Cat, Msg tea.Msg) Cat {
	T.Helper()
	Model, Cmd := C.Update(Msg)
	return Follow(T, Model.(Cat), Cmd)
}

// Run the commands the cat hands back, feeding their results back to it.
func Follow(T *testing.T, C Cat, Cmd tea.Cmd) Cat {
	T.Helper()
	for _, Msg := range Unbatch(Cmd) {
		switch Msg.(type) {
		case SearchMsg, HissMsg, SavedMsg, PedigreeMsg:
			Model, _ := C.Update(Msg)
			C = Model.(Cat)
		}
	}
	return C
}

// Run a command, flattening batches, and collect what comes back.
func Unbatch(Cmd tea.Cmd) []tea.Msg {
	if Cmd == nil {
		return nil
	}
	Msg := Cmd()
	Batch, ok := Msg.(tea.BatchMsg)
	if !ok {
		return []tea.Msg{Msg}
	}
	var Msgs []tea.Msg
	for _, Inner := range Batch {
		Msgs = append(Msgs, Unbatch(Inner)...)
	}
	return Msgs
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

// How many rows the active tab holds.
func Rows(C Cat) int { T := C.Table(); return T.TotalRows() }

// Which page the active tab is on.
func Page(C Cat) int { T := C.Table(); return T.CurrentPage() }

func Screen(C Cat) string { return ansi.Strip(C.View().Content) }

func Awake(T *testing.T) Cat {
	T.Helper()
	C := Кошка(Closet{Coats: Coats, Light: "auto"})
	C = Follow(T, C, C.Init())
	C = Poke(T, C, tea.WindowSizeMsg{Width: 120, Height: 40})
	if C.Meow != "" {
		T.Fatalf("the cat woke up grumpy: %s", C.Meow)
	}
	return C
}

func TestTheCatStretchesBeforeSizing(T *testing.T) {
	if !strings.Contains(Screen(Кошка(Closet{Coats: Coats, Light: "auto"})), "stretching") {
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
	for _, Want := range []string{"Кошка", "Whole Litter", "Pulsars", "RRATs", "FRBs", "Magnetars", "LPTs", "Browsing objects"} {
		if !strings.Contains(S, Want) {
			T.Errorf("screen is missing %q", Want)
		}
	}
	if Lines := strings.Count(S, "\n") + 1; Lines > 40 {
		T.Errorf("the cat is too long: %d lines in a 40-line terminal", Lines)
	}
	for _, Line := range strings.Split(S, "\n") {
		if W := lip.Width(Line); W > 120 {
			T.Errorf("the cat is too wide: %d cells in a 120-cell terminal", W)
			break
		}
	}
}

func TestTheCatWanders(T *testing.T) {
	C := Awake(T)
	C = Poke(T, C, Press(tea.KeyTab, 0))
	if C.Kitty().Name() != "Pulsars" {
		T.Fatalf("Tab should go to the Pulsars tab, not %s", C.Kitty().Name())
	}
	S := Screen(C)
	for _, Want := range []string{"J0002+6216", "Browsing pulsars", "ATNF 2.9.0", "Period, in seconds"} {
		if !strings.Contains(S, Want) {
			T.Errorf("the Pulsars tab is missing %q", Want)
		}
	}
	C = Poke(T, C, Press(tea.KeyTab, tea.ModShift))
	C = Poke(T, C, Press(tea.KeyTab, tea.ModShift))
	if C.Kitty().Name() != "LPTs" {
		T.Fatalf("Shift+Tab twice should wrap round to LPTs, not %s", C.Kitty().Name())
	}
	if !strings.Contains(Screen(C), "AR Scorpii") {
		T.Error("the LPTs tab should list AR Scorpii")
	}
}

func TestTheCatSearchesEverything(T *testing.T) {
	C := Awake(T)
	C = Poke(T, C, Press('f', tea.ModCtrl))
	if C.Mood != Searching {
		T.Fatal("Ctrl+F should put the cat in a searching mood")
	}
	C = Type(T, C, "1935")
	S := Screen(C)
	for _, Want := range []string{"ASKAP J193505.1+214841.0", "Magnetars (1)", "LPTs (1)"} {
		if !strings.Contains(S, Want) {
			T.Errorf("searching for 1935 should show %q", Want)
		}
	}

	// Every tab is searched, not just the one on show.
	C = Poke(T, C, Press(tea.KeyTab, 0))
	if !strings.Contains(Screen(C), "No pulsars found.") && Rows(C) == 0 {
		T.Error("an empty tab should say so")
	}

	// Enter keeps the results, and lets the cat browse them.
	C = Poke(T, C, Press(tea.KeyEnter, 0))
	if C.Mood != Browsing || C.Finder.Value() != "1935" {
		T.Fatalf("Enter should browse the results (mood %v, query %q)", C.Mood, C.Finder.Value())
	}
	C = Poke(T, C, Press(tea.KeyTab, 0))
	C = Poke(T, C, Press(tea.KeyTab, 0))
	C = Poke(T, C, Press(tea.KeyTab, 0))
	if C.Kitty().Name() != "Magnetars" || Rows(C) != 1 {
		T.Errorf("the Magnetars tab should still hold the one search result")
	}

	// Esc while browsing clears the search everywhere.
	C = Poke(T, C, Press(tea.KeyEscape, 0))
	if C.Finder.Value() != "" {
		T.Fatal("Esc should clear the search")
	}
	if Rows(C) < 30 {
		T.Errorf("clearing the search should bring every magnetar back, got %d", Rows(C))
	}
}

func TestTheCatCancelsSearches(T *testing.T) {
	C := Awake(T)
	C = Poke(T, C, Press(tea.KeyTab, 0))
	C = Poke(T, C, Press('f', tea.ModCtrl))
	C = Type(T, C, "J0437")
	S := Screen(C)
	if !strings.Contains(S, "J0437-4715") || strings.Contains(S, "J0002+6216") {
		T.Error("search for J0437 should find only J0437-4715")
	}
	C = Poke(T, C, Press(tea.KeyEscape, 0))
	if C.Mood != Browsing || C.Finder.Value() != "" {
		T.Fatal("Esc should cancel the search")
	}
	if !strings.Contains(Screen(C), "J0002+6216") {
		T.Error("cancelling the search should bring every pulsar back")
	}
}

func TestTheCatIgnoresStaleSearches(T *testing.T) {
	C := Awake(T)
	Before := Rows(C)
	Model, _ := C.Update(SearchMsg{Query: "something old", Rows: make([][]table.Row, len(C.Litter))})
	C = Model.(Cat)
	if Rows(C) != Before {
		T.Error("a search the cat has moved on from should be ignored")
	}
}

func TestTheCatSavesSearches(T *testing.T) {
	Dir := T.TempDir()
	Here, _ := os.Getwd()
	os.Chdir(Dir)
	defer os.Chdir(Here)

	C := Awake(T)
	C = Poke(T, C, Press('f', tea.ModCtrl))
	C = Type(T, C, "1935")
	C = Poke(T, C, Press('s', tea.ModCtrl))
	if !strings.HasPrefix(C.Meow, "Purr-served ") || !strings.HasSuffix(C.Meow, "objects → koshka.json") {
		T.Fatalf("the cat should say what it saved, but said %q", C.Meow)
	}
	Bytes, err := os.ReadFile(filepath.Join(Dir, "koshka.json"))
	if err != nil {
		T.Fatal(err)
	}
	var Saved map[string][]map[string]any
	if err := json.Unmarshal(Bytes, &Saved); err != nil {
		T.Fatal(err)
	}
	if len(Saved["magnetars"]) != 1 || len(Saved["lpts"]) != 1 {
		T.Errorf("koshka.json should hold one magnetar and one LPT, got %v", Saved)
	}
}

func TestTheCatTurnsPages(T *testing.T) {
	C := Awake(T)
	if Page(C) != 1 {
		T.Fatalf("the cat should start on page 1, not %d", Page(C))
	}
	C = Poke(T, C, Press(tea.KeyRight, 0))
	if Page(C) != 2 {
		T.Errorf("→ should go to the next page, got page %d", Page(C))
	}
	C = Poke(T, C, Press(tea.KeyLeft, 0))
	if Page(C) != 1 {
		T.Errorf("← should go back a page, got page %d", Page(C))
	}
}

func TestTheCatChangesCoats(T *testing.T) {
	C := Awake(T)
	if !strings.Contains(C.View().Content, "223;46;46") {
		T.Fatal("the cat should start out in its koshka red")
	}
	C = Poke(T, C, Press('t', tea.ModCtrl))
	if C.Closet.Coat().Name != "tabby" || C.Meow != "Now wearing the tabby coat." {
		T.Fatalf("Ctrl+T should put on the tabby coat; wearing %q, saying %q", C.Closet.Coat().Name, C.Meow)
	}
	if C.Sass.Title.GetBackground() != Coats[1].Dark.Accent {
		T.Error("a new coat should restyle the cat")
	}
	if Raw := C.View().Content; strings.Contains(Raw, "223;46;46") || !strings.Contains(Raw, "200;100;30") {
		T.Error("a new coat should restyle everything, tables and all, leaving no koshka red behind")
	}
	for range len(Coats) - 1 {
		C = Poke(T, C, Press('t', tea.ModCtrl))
	}
	if C.Closet.Worn != 0 {
		T.Errorf("the closet should wrap round to the first coat, not %d", C.Closet.Worn)
	}
	if !strings.Contains(Screen(C), "Whole Litter") {
		T.Error("the cat should still draw itself after changing coats")
	}

	// Coats are for browsing: while searching, Ctrl+T does nothing.
	C = Poke(T, C, Press('f', tea.ModCtrl))
	C = Poke(T, C, Press('t', tea.ModCtrl))
	if C.Closet.Worn != 0 {
		T.Error("Ctrl+T should not change coats while searching")
	}
}

func TestTheCatSuitsTheTerminal(T *testing.T) {
	C := Awake(T)
	C = Poke(T, C, tea.BackgroundColorMsg{Color: lip.Color("#FFFFFF")})
	if C.Dark || C.Sass.Title.GetBackground() != Coats[0].Light.Accent {
		T.Error("on a light terminal, the cat should show its light pelt")
	}
	C.Closet.Light = "dark"
	C = Poke(T, C, tea.BackgroundColorMsg{Color: lip.Color("#FFFFFF")})
	if C.Sass.Title.GetBackground() != Coats[0].Dark.Accent {
		T.Error(`with light = "dark", the cat should keep its dark pelt`)
	}
}
