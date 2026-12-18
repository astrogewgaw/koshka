package app

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

type Mood int

const (
	Browsing  Mood = 0
	Searching Mood = 1
)

func (M Mood) String() string {
	return [...]string{
		"  Browsing",
		"🔎 Searching",
	}[M]
}

func (C *Cat) MoodyPaws() {
	Searched := C.Finder.Value() != ""
	switch C.Mood {
	case Searching:
		C.Finder.Focus()
		C.SetTable(C.Table().Focused(false))
		C.Paws.Quit.SetEnabled(false)
		C.Paws.RowUp.SetEnabled(false)
		C.Paws.Search.SetEnabled(false)
		C.Paws.RowDown.SetEnabled(false)
		C.Paws.NextPage.SetEnabled(false)
		C.Paws.PrevPage.SetEnabled(false)
		C.Paws.Scroll.SetEnabled(false)
		C.Paws.Pounce.SetEnabled(true)
		C.Paws.ClearSearch.SetEnabled(false)
		C.Paws.ToggleFullHelp.SetEnabled(false)
		C.Paws.CancelSearching.SetEnabled(true)
		C.Paws.ChangeCoat.SetEnabled(false)
	default:
		C.Finder.Blur()
		C.SetTable(C.Table().Focused(true))
		C.Paws.Quit.SetEnabled(true)
		C.Paws.RowUp.SetEnabled(true)
		C.Paws.Search.SetEnabled(true)
		C.Paws.RowDown.SetEnabled(true)
		C.Paws.NextPage.SetEnabled(true)
		C.Paws.PrevPage.SetEnabled(true)
		C.Paws.Scroll.SetEnabled(true)
		C.Paws.Pounce.SetEnabled(false)
		C.Paws.ClearSearch.SetEnabled(Searched)
		C.Paws.ToggleFullHelp.SetEnabled(true)
		C.Paws.CancelSearching.SetEnabled(false)
		C.Paws.ChangeCoat.SetEnabled(true)
	}
}

func (C *Cat) BrowseMood(msg tea.Msg) tea.Cmd {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	T, cmd := C.Table().Update(msg)
	C.SetTable(T)
	cmds = append(cmds, cmd)
	C.UpdateFooter()

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, C.Paws.Quit):
			return tea.Quit
		case key.Matches(msg, C.Paws.ToggleFullHelp):
			C.Help.ShowAll = !C.Help.ShowAll
		case key.Matches(msg, C.Paws.Search):
			C.Mood = Searching
			C.MoodyPaws()
			return textinput.Blink
		case key.Matches(msg, C.Paws.ClearSearch):
			C.Finder.Reset()
			C.MoodyPaws()
			cmds = append(cmds, ApplySearch(C))
		}
	}

	return tea.Batch(cmds...)
}

func (C *Cat) SearchMood(msg tea.Msg) tea.Cmd {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, C.Paws.CancelSearching):
			C.Mood = Browsing
			C.Finder.Reset()
			C.MoodyPaws()
			return ApplySearch(C)
		case key.Matches(msg, C.Paws.Pounce):
			// Keep what was found, and go back to browsing through it.
			C.Mood = Browsing
			C.MoodyPaws()
			return nil
		}
	}

	NewFinder, Input := C.Finder.Update(msg)
	InputChanged := C.Finder.Value() != NewFinder.Value()
	C.Finder = NewFinder
	cmds = append(cmds, Input)

	if InputChanged {
		cmds = append(cmds, ApplySearch(C))
	}

	return tea.Batch(cmds...)
}
