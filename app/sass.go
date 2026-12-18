package app

import (
	"fmt"
	"image/color"

	lip "charm.land/lipgloss/v2"
)

// A few size constants. Since lipgloss v2, widths and heights include the borders.
const (
	BS  = 1 // Border size.
	THH = 3 // Height of the table header, with borders.
	TFH = 3 // Height of the table footer, with borders.
	FHH = 7 // Height of the full help menu, with borders.
	SHH = 3 // Height of the short help menu, with borders.
)

// The cat's sass: every style it draws with, groomed from one pelt.
type Sass struct {
	Title        lip.Style
	SearchBar    lip.Style
	SearchText   lip.Style
	SearchPrompt lip.Style
	Cursor       color.Color
	Spinner      lip.Style
	Console      lip.Style
	Table        lip.Style
	TableColumn  lip.Style
	TableRowPick lip.Style
	TableFooter  lip.Style
	Help         lip.Style
	Comments     lip.Style
	Litter       lip.Style
	ActiveTab    lip.Style
	InactiveTab  lip.Style
	EmptyTab     lip.Style
	MoodyBar     lip.Style
	Moody        lip.Style
	Quiet        lip.Style // Things that can wait, and quiet borders.
}

// Groom the cat: build every style from a pelt.
func Groom(P Pelt) Sass {
	S := Sass{
		Title: lip.NewStyle().
			Bold(true).
			Padding(0, 1).
			Margin(1, 1, 1, 1).
			Foreground(P.Text).
			Background(P.Accent),

		SearchBar: lip.NewStyle().
			BorderStyle(lip.RoundedBorder()).
			BorderForeground(P.Text),

		SearchText:   lip.NewStyle().Foreground(P.Text),
		SearchPrompt: lip.NewStyle().Foreground(P.Text),
		Cursor:       P.Accent,
		Spinner:      lip.NewStyle().Foreground(P.Accent),

		Console: lip.NewStyle().
			Foreground(P.Text).
			BorderForeground(P.Text).
			BorderStyle(lip.RoundedBorder()),

		Table: lip.NewStyle().
			Foreground(P.Text).
			BorderForeground(P.Text),

		TableColumn: lip.NewStyle().
			Bold(true).
			Align(lip.Center).
			Foreground(P.Text),

		TableRowPick: lip.NewStyle().
			Bold(true).
			Background(P.Accent).
			Foreground(P.Text),

		TableFooter: lip.NewStyle().
			Bold(true).
			Foreground(P.Text),

		Help: lip.NewStyle().
			BorderStyle(lip.RoundedBorder()).
			BorderForeground(P.Muted),

		Comments: lip.NewStyle().
			Foreground(P.Text).
			BorderForeground(P.Text).
			BorderStyle(lip.RoundedBorder()),

		Litter: lip.NewStyle().Padding(0, 1),

		ActiveTab: lip.NewStyle().
			Bold(true).
			Padding(0, 1).
			Margin(0, 1, 0, 0).
			Foreground(P.Text).
			Background(P.Accent),

		InactiveTab: lip.NewStyle().
			Padding(0, 1).
			Margin(0, 1, 0, 0).
			Foreground(P.Text).
			Background(P.Muted),

		EmptyTab: lip.NewStyle().
			Padding(0, 1).
			Margin(0, 1, 0, 0).
			Foreground(P.Muted),

		MoodyBar: lip.NewStyle().
			Foreground(P.Ink).
			Background(P.Text),

		Quiet: lip.NewStyle().Foreground(P.Muted),
	}
	S.Moody = lip.NewStyle().
		Inherit(S.MoodyBar).
		Italic(true).
		Padding(0, 1).
		Align(lip.Center)
	return S
}

func (C Cat) TitleBar() string { return C.Sass.Title.Render(C.Name) }

func (C Cat) TableView() string {
	var txt string

	W := C.W - (2 * BS)
	H := C.H -
		lip.Height(C.TitleBar()) -
		lip.Height(C.LitterView()) -
		lip.Height(C.HelpView()) -
		lip.Height(C.FinderView()) -
		lip.Height(C.MoodyBar()) -
		(2 * BS)

	if T := C.Table(); T.TotalRows() != 0 {
		txt = T.View()
	} else {
		txt = fmt.Sprintf("No %s found.", C.Kitty().Noun())
	}

	return C.Sass.Console.Render(
		lip.Place(
			W,
			H,
			lip.Center,
			lip.Center,
			txt))
}

func (C Cat) FinderView() string {
	return C.Sass.SearchBar.
		Width(C.W).
		Render(C.Finder.View())
}

// The help box takes whatever room the legend leaves.
func (C Cat) HelpView() string {
	W := max(C.W-C.LegendWidth(), 0)
	H := C.Help
	H.SetWidth(max(W-2*BS, 0))
	return C.Sass.Help.
		Height(FHH).
		Width(W).
		Render(H.View(C.Paws))
}

// The legend box is just wide enough for the widest legend in the litter, so it never wraps.
func (C Cat) LegendWidth() int {
	W := 0
	for _, K := range C.Litter {
		W = max(W, lip.Width(K.Legend()))
	}
	return min(W+2*BS+2, C.W/2)
}

func (C Cat) CommentsView() string {
	return C.Sass.Comments.
		Height(FHH).
		Align(lip.Right).
		Padding(0, 1).
		Width(C.LegendWidth()).
		Render(C.Kitty().Legend())
}

func (C Cat) MoodyBar() string {
	return C.Sass.MoodyBar.
		Width(C.W).
		Render(
			lip.JoinHorizontal(
				lip.Top,
				C.Sass.Moody.
					Width(C.W).
					Render(C.MoodText())))
}

// What the cat is up to: "  Browsing pulsars... (ATNF Pulsar Catalogue 2.9.0) · Hiss! ..."
func (C Cat) MoodText() string {
	Text := fmt.Sprintf("%s %s...", C.Mood, C.Kitty().Noun())
	if P := C.PedigreeOf(); P != "" {
		Text += " (" + P + ")"
	}
	if C.Meow != "" {
		Text += " · " + C.Meow
	}
	return Text
}
