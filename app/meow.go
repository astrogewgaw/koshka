package app

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	"github.com/astrogewgaw/koshka/data"
	"github.com/evertras/bubble-table/table"

	tea "charm.land/bubbletea/v2"
	lip "charm.land/lipgloss/v2"
)

func CreateFinder() textinput.Model {
	tx := textinput.New()
	tx.Prompt = "❯ "
	tx.CharLimit = 50
	tx.SetStyles(textinput.Styles{
		Focused: textinput.StyleState{
			Text:   SearchTextStyle,
			Prompt: SearchPromptStyle,
		},
		Blurred: textinput.StyleState{
			Text:   SearchTextStyle,
			Prompt: SearchPromptStyle,
		},
		Cursor: textinput.CursorStyle{
			Color: SearchCursorColor,
			Blink: true,
		},
	})
	return tx
}

func CreatePaws() Paws {
	return Paws{
		Quit:            key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "Quit.")),
		ForceQuit:       key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("Ctrl+C", "Force quit.")),
		RowUp:           key.NewBinding(key.WithKeys("up"), key.WithHelp("↑", "Up")),
		RowDown:         key.NewBinding(key.WithKeys("down"), key.WithHelp("↓", "Down")),
		PrevPage:        key.NewBinding(key.WithKeys("left", "pgup"), key.WithHelp("←/PgUp", "Prev Page")),
		NextPage:        key.NewBinding(key.WithKeys("right", "pgdown"), key.WithHelp("→/PgDn", "Next Page")),
		Search:          key.NewBinding(key.WithKeys("ctrl+f"), key.WithHelp("Ctrl+F", "Search the cat-alogs!")),
		ClearSearch:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "Clear search.")),
		ToggleFullHelp:  key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "Toggle full help.")),
		CancelSearching: key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "Cancel search.")),
		SaveSearchData:  key.NewBinding(key.WithKeys("ctrl+s"), key.WithHelp("Ctrl+S", "Save your search.")),
	}
}

// The application model.
type Cat struct {
	W int
	H int

	Name    string
	Author  string
	Website string

	Meow    string // A passing remark from the cat, shown in the status bar.
	Catalog data.Catalog

	Mood   Mood
	Paws   Paws
	Help   help.Model
	Table  table.Model
	Finder textinput.Model
}

// The default application state.
func Кошка() Cat {
	C := Cat{
		Name:    "Кошка",
		Author:  "Ujjwal Panda",
		Website: "https://github.com/astrogewgaw/koshka",

		Catalog: data.Pulsars{},

		Mood:   Browsing,
		Help:   help.New(),
		Paws:   CreatePaws(),
		Finder: CreateFinder(),
	}
	C.Table = CreateEmptyTable(C.Catalog)
	return C
}

// The cat hisses when something goes wrong.
type HissMsg struct{ Err error }

func (C *Cat) Hiss(err error) { C.Meow = "Hiss! " + err.Error() }

// Fetch every row of the cat-alog, off the main loop.
func (C Cat) Init() tea.Cmd { return ApplySearch(&C) }

func (C Cat) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	C.MoodyPaws()
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		C.W = msg.Width
		C.H = msg.Height
		C.Help.SetWidth(msg.Width)
		C.Finder.SetWidth(msg.Width - lip.Width(C.Finder.Prompt) - 4)
		C.Table = C.Table.WithPageSize(C.TableRoom())

	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, C.Paws.ForceQuit):
			return C, tea.Quit
		case key.Matches(msg, C.Paws.SaveSearchData):
			SaveSearch(&C)
			return C, nil
		}
	case SearchMsg:
		C.UpdateTable(msg)
		return C, nil
	case HissMsg:
		C.Hiss(msg.Err)
		return C, nil
	}

	if C.Mood == Browsing {
		cmds = append(cmds, C.BrowseMood(msg))
	} else {
		cmds = append(cmds, C.SearchMood(msg))
	}

	return C, tea.Batch(cmds...)
}

func (C Cat) View() tea.View {
	var V tea.View
	if C.W == 0 || C.H == 0 {
		V = tea.NewView("The cat is stretching...")
	} else {
		V = tea.NewView(C.Purr())
	}
	V.AltScreen = true
	V.MouseMode = tea.MouseModeAllMotion
	V.WindowTitle = C.Name
	return V
}

// Render the whole cat, top to tail.
func (C Cat) Purr() string {
	return lip.JoinVertical(
		lip.Left,
		C.TitleBar(),
		C.FinderView(),
		C.TableView(),
		lip.JoinHorizontal(
			lip.Bottom,
			C.HelpView(),
			C.CommentsView(),
		),
		C.MoodyBar())
}
