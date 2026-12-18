package app

import (
	"errors"
	"fmt"

	"github.com/astrogewgaw/koshka/data"
	"github.com/evertras/bubble-table/table"

	tea "charm.land/bubbletea/v2"
	lip "charm.land/lipgloss/v2"
)

// What a search across the whole litter found: one set of rows per tab.
type SearchMsg struct {
	Query string
	Rows  [][]table.Row
	Err   error
}

// The cat saved a search.
type SavedMsg struct {
	Path  string
	Count int
}

// Where each cat-alog came from, keyed by table.
type PedigreeMsg map[string]string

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
		// No style of its own: each row wears the table's, so a new coat restyles it.
		Rows = append(Rows, table.NewRow(Cells))
	}
	return Rows, nil
}

// Search every cat-alog in the litter at once, off the main loop.
func ApplySearch(C *Cat) tea.Cmd {
	Litter, Query := C.Litter, C.Finder.Value()
	return func() tea.Msg {
		Msg := SearchMsg{Query: Query, Rows: make([][]table.Row, len(Litter))}
		var Errs []error
		for i, K := range Litter {
			Rows, err := DataIntoTable(K, Query)
			if err != nil {
				Errs = append(Errs, fmt.Errorf("%s: %w", K.Name(), err))
			}
			Msg.Rows[i] = Rows
		}
		Msg.Err = errors.Join(Errs...)
		return Msg
	}
}

// Save everything the search found, in every cat-alog, to one JSON file.
func SaveSearch(C *Cat) tea.Cmd {
	Litter, Query := data.WholeLitter{Kittens: data.Kittens()}, C.Finder.Value()
	const Path = "koshka.json"
	return func() tea.Msg {
		Records, err := Litter.Records(Query)
		if err == nil {
			err = data.WriteJSON(Records, Path)
		}
		if err != nil {
			return HissMsg{err}
		}
		return SavedMsg{Path: Path, Count: data.Count(Records)}
	}
}

// Find out where each cat-alog came from.
func SniffPedigrees(Litter []data.Catalog) tea.Cmd {
	return func() tea.Msg {
		Pedigrees := PedigreeMsg{}
		for _, K := range Litter {
			Table := K.Scent().Table
			if Table == "" {
				continue
			}
			// An older litter box may not know its pedigree; that's fine.
			if P, err := data.Pedigree(Table); err == nil && P.VERSION != "" {
				Pedigrees[Table] = P.Breed()
			}
		}
		return Pedigrees
	}
}

func Plural(N int, Word string) string {
	if N == 1 {
		return Word
	}
	return Word + "s"
}

func CreateEmptyTable(Cat data.Catalog, S Sass) table.Model {
	var Cols []table.Column
	for _, Col := range Cat.Columns() {
		Cols = append(Cols, table.NewColumn(Col.Key, Col.Title, Col.Width))
	}

	keys := table.DefaultKeyMap()
	keys.RowUp.SetKeys("up")
	keys.RowDown.SetKeys("down")
	keys.PageUp.SetKeys("left", "pgup")
	keys.PageDown.SetKeys("right", "pgdown")
	keys.ScrollLeft.SetKeys("shift+left")
	keys.ScrollRight.SetKeys("shift+right")

	return Restyle(table.New(Cols).
		Focused(false).
		WithKeyMap(keys).
		WithPageSize(10).
		WithHorizontalFreezeColumnCount(1).
		SortByAsc(Cols[0].Key()), S)
}

// Dress a table in the cat's sass.
func Restyle(T table.Model, S Sass) table.Model {
	return T.
		WithBaseStyle(S.Table).
		HeaderStyle(S.TableColumn).
		HighlightStyle(S.TableRowPick)
}

func (C *Cat) UpdateFooter() {
	T := C.Table()
	C.SetTable(T.WithStaticFooter(
		C.Sass.TableFooter.Render(
			fmt.Sprintf(
				"Pg. %d of %d | Total number of %s: %d.",
				T.CurrentPage(),
				T.MaxPages(),
				C.Kitty().Noun(),
				T.TotalRows()))))
}

// Fill every tab's table with what the search found.
func (C *Cat) UpdateTables(Msg SearchMsg) {
	if Msg.Query != C.Finder.Value() {
		return // A stale search: the cat has moved on.
	}
	if Msg.Err != nil {
		C.Hiss(Msg.Err)
	}
	for i, K := range C.Litter {
		C.Tables[i] = CreateEmptyTable(K, C.Sass).WithRows(Msg.Rows[i])
	}
	C.MoodyPaws()
	C.Resize()
}

// Fit every table to the terminal.
func (C *Cat) Resize() {
	for i := range C.Tables {
		C.Tables[i] = C.Tables[i].
			WithPageSize(C.TableRoom()).
			WithMaxTotalWidth(max(C.W-2*BS, 20))
	}
	C.UpdateFooter()
}

// How many rows the cat can fit in the table, after making room for everything else.
func (C Cat) TableRoom() int {
	Room := C.H -
		lip.Height(C.TitleBar()) -
		lip.Height(C.LitterView()) -
		lip.Height(C.FinderView()) -
		lip.Height(C.HelpView()) -
		lip.Height(C.MoodyBar()) -
		THH - TFH - (FHH - SHH)
	return max(Room, 1)
}
