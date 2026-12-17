package app

import (
	"fmt"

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

// Color scheme.
const (
	C0 = "#000000"
	C1 = "#DF2E2E"
	C2 = "#FFF7AE"
	C3 = "#3C3C3C"
)

var (
	KoshkaStyle = lip.NewStyle().Padding(1, 2, 1, 2)

	TitleStyle = lip.NewStyle().
			Bold(true).
			Padding(0, 1).
			Margin(1, 1, 1, 1).
			Foreground(lip.Color(C2)).
			Background(lip.Color(C1))

	DescStyle = lip.NewStyle().
			Italic(true).
			Margin(0, 0, 1, 0).
			Padding(0, 1, 0, 2).
			Foreground(lip.Color(C2))

	SearchBarStyle = lip.NewStyle().
			BorderStyle(lip.RoundedBorder()).
			BorderForeground(lip.Color(C2))

	SearchTextStyle   = lip.NewStyle()
	SearchPromptStyle = lip.NewStyle()
	SearchCursorColor = lip.Color(C1)
	ActiveDotStyle    = lip.NewStyle()
	InactiveDotStyle  = lip.NewStyle()
	SpinnerStyle      = lip.NewStyle().Foreground(lip.Color(C1))

	ConsoleStyle = lip.NewStyle().
			Foreground(lip.Color(C2)).
			BorderForeground(lip.Color(C2)).
			BorderStyle(lip.RoundedBorder())

	TableStyle = lip.NewStyle().
			Foreground(lip.Color(C2)).
			BorderForeground(lip.Color(C2))

	TableColumnStyle = lip.NewStyle().
				Bold(true).
				Align(lip.Center).
				Foreground(lip.Color(C2))

	TableRowNormalStyle = lip.NewStyle().
				Foreground(lip.Color(C2))

	TableRowSelectedStyle = lip.NewStyle().
				Bold(true).
				Background(lip.Color(C1)).
				Foreground(lip.Color(C2))

	TableFooterStyle = lip.NewStyle().
				Bold(true).
				Foreground(lip.Color(C2))

	HelpStyle = lip.NewStyle().
			BorderStyle(lip.RoundedBorder()).
			BorderForeground(lip.Color(C3))

	CommentsStyle = lip.NewStyle().
			Foreground(lip.Color(C2)).
			BorderForeground(lip.Color(C2)).
			BorderStyle(lip.RoundedBorder())

	LitterStyle = lip.NewStyle().Padding(0, 1)

	ActiveTabStyle = lip.NewStyle().
			Bold(true).
			Padding(0, 1).
			Margin(0, 1, 0, 0).
			Foreground(lip.Color(C2)).
			Background(lip.Color(C1))

	InactiveTabStyle = lip.NewStyle().
				Padding(0, 1).
				Margin(0, 1, 0, 0).
				Foreground(lip.Color(C2)).
				Background(lip.Color(C3))

	EmptyTabStyle = lip.NewStyle().
			Padding(0, 1).
			Margin(0, 1, 0, 0).
			Foreground(lip.Color(C3))

	MoodyBarStyle = lip.NewStyle().
			Foreground(lip.Color(C0)).
			Background(lip.Color(C2))

	MoodyStyle = lip.NewStyle().
			Inherit(MoodyBarStyle).
			Italic(true).
			Padding(0, 1).
			Align(lip.Center)
)

func (C Cat) TitleBar() string { return TitleStyle.Render(C.Name) }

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

	return ConsoleStyle.Render(
		lip.Place(
			W,
			H,
			lip.Center,
			lip.Center,
			txt))
}

func (C Cat) FinderView() string {
	return SearchBarStyle.
		Width(C.W).
		Render(C.Finder.View())
}

// The help box takes whatever room the legend leaves.
func (C Cat) HelpView() string {
	W := max(C.W-C.LegendWidth(), 0)
	H := C.Help
	H.SetWidth(max(W-2*BS, 0))
	return HelpStyle.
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
	return CommentsStyle.
		Height(FHH).
		Align(lip.Right).
		Padding(0, 1).
		Width(C.LegendWidth()).
		Render(C.Kitty().Legend())
}

func (C Cat) MoodyBar() string {
	return MoodyBarStyle.
		Width(C.W).
		Render(
			lip.JoinHorizontal(
				lip.Top,
				MoodyStyle.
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
