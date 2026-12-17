package app

import (
	"fmt"

	"github.com/astrogewgaw/koshka/data"
	"github.com/evertras/bubble-table/table"

	tea "charm.land/bubbletea/v2"
	lip "charm.land/lipgloss/v2"
)

type SearchMsg []table.Row

// Turn whatever the cat-alog finds into table rows.
func DataIntoTable(Cat data.Catalog, Search string) ([]table.Row, error) {
	Found, err := Cat.Search(Search)
	if err != nil {
		return nil, err
	}
	Rows := make([]table.Row, 0, len(Found))
	for _, Item := range Found {
		Cells := table.RowData{}
		for K, V := range Item {
			Cells[K] = V
		}
		Rows = append(Rows, table.NewRow(Cells).WithStyle(TableRowNormalStyle))
	}
	return Rows, nil
}

func ApplySearch(C *Cat) tea.Cmd {
	Cat, Str := C.Catalog, C.Finder.Value()
	return func() tea.Msg {
		Rows, err := DataIntoTable(Cat, Str)
		if err != nil {
			return HissMsg{err}
		}
		return SearchMsg(Rows)
	}
}

func SaveSearch(C *Cat) {
	Path := C.Catalog.Noun() + ".json"
	if err := data.SaveSearch(C.Catalog, C.Finder.Value(), Path); err != nil {
		C.Hiss(err)
		return
	}
	C.Meow = fmt.Sprintf("Purr-served the search → %s", Path)
}

func CreateEmptyTable(Cat data.Catalog) table.Model {
	var Cols []table.Column
	for _, Col := range Cat.Columns() {
		Cols = append(Cols, table.NewColumn(Col.Key, Col.Title, Col.Width))
	}

	keys := table.DefaultKeyMap()
	keys.RowUp.SetKeys("up")
	keys.RowDown.SetKeys("down")
	keys.PageUp.SetKeys("left", "pgup")
	keys.PageDown.SetKeys("right", "pgdown")

	return table.New(Cols).
		Focused(true).
		WithKeyMap(keys).
		WithPageSize(10).
		WithBaseStyle(TableStyle).
		HeaderStyle(TableColumnStyle).
		HighlightStyle(TableRowSelectedStyle).
		SortByAsc(Cols[0].Key())
}

func (C *Cat) UpdateFooter() {
	C.Table = C.Table.WithStaticFooter(
		TableFooterStyle.Render(
			fmt.Sprintf(
				"Pg. %d of %d | Total number of %s: %d.",
				C.Table.CurrentPage(),
				C.Table.MaxPages(),
				C.Catalog.Noun(),
				C.Table.TotalRows())))
}

func (C *Cat) UpdateTable(Msg SearchMsg) {
	C.Table = CreateEmptyTable(C.Catalog).
		WithPageSize(C.TableRoom()).
		WithRows(Msg)
	C.UpdateFooter()
}

// How many rows the cat can fit in the table, after making room for everything else.
func (C Cat) TableRoom() int {
	Room := C.H -
		lip.Height(C.TitleBar()) -
		lip.Height(C.FinderView()) -
		lip.Height(C.HelpView()) -
		lip.Height(C.MoodyBar()) -
		THH - TFH - (FHH - SHH)
	return max(Room, 1)
}
