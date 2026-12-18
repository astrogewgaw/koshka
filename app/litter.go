package app

import (
	"fmt"

	"github.com/astrogewgaw/koshka/data"
	"github.com/evertras/bubble-table/table"

	lip "charm.land/lipgloss/v2"
)

// The litter: every cat-alog, each with its own tab and table.
// The first tab is the Whole Litter: every cat-alog at once.
func CreateLitter() []data.Catalog {
	Kittens := data.Kittens()
	return append([]data.Catalog{data.WholeLitter{Kittens: Kittens}}, Kittens...)
}

// The cat-alog on the active tab.
func (C Cat) Kitty() data.Catalog { return C.Litter[C.Kitten] }

// The table on the active tab.
func (C Cat) Table() table.Model { return C.Tables[C.Kitten] }

func (C *Cat) SetTable(T table.Model) { C.Tables[C.Kitten] = T }

// Wander over to another tab, wrapping around at either end.
func (C *Cat) Wander(Step int) {
	C.Tables[C.Kitten] = C.Tables[C.Kitten].Focused(false)
	C.Kitten = (C.Kitten + Step + len(C.Litter)) % len(C.Litter)
	C.MoodyPaws()
	C.UpdateFooter()
}

// The tab bar.
func (C Cat) LitterView() string {
	var Tabs []string
	for i, K := range C.Litter {
		Label := K.Name()
		Style := C.Sass.InactiveTab
		if C.Finder.Value() != "" {
			N := C.Tables[i].TotalRows()
			Label = fmt.Sprintf("%s (%d)", Label, N)
			if N == 0 {
				Style = C.Sass.EmptyTab
			}
		}
		if i == C.Kitten {
			Style = C.Sass.ActiveTab
		}
		Tabs = append(Tabs, Style.Render(Label))
	}
	return C.Sass.Litter.Width(C.W).Render(lip.JoinHorizontal(lip.Top, Tabs...))
}

// Where the active cat-alog came from, e.g. "ATNF Pulsar Catalogue 2.9.0".
func (C Cat) PedigreeOf() string {
	Table := C.Kitty().Scent().Table
	if Table == "" {
		return ""
	}
	return C.Pedigrees[Table]
}
