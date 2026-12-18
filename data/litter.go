package data

import (
	"fmt"
	"strings"
)

// The kittens: every cat-alog Кошка knows, in the order of the tabs.
func Kittens() []Catalog {
	return []Catalog{Pulsars{}, RRATs{}, FRBs{}, Magnetars{}, LPTs{}}
}

// One sighting of an object, in the columns every cat-alog shares.
type Sighting struct {
	NAME    NullString
	CATALOG NullString
	P0      NullFloat
	DM      NullFloat
	RAJ     NullString
	DECJ    NullString
}

// The Whole Litter: every cat-alog at once, in the columns they all share.
type WholeLitter struct{ Kittens []Catalog }

func (WholeLitter) Name() string { return "Whole Litter" }
func (WholeLitter) Noun() string { return "objects" }
func (WholeLitter) Scent() Scent { return Scent{} }

func (WholeLitter) Columns() []Column {
	return []Column{
		{"NAME", "Name", 27},
		{"CATALOG", "Cat-alog", 10},
		{"P0", "P", 14},
		{"DM", "DM", 10},
		{"RAJ", "RA", 14},
		{"DECJ", "Dec", 14},
	}
}

func (WholeLitter) Legend() string {
	return "Every cat-alog at once.\n" +
		"P: Period, in seconds.\n" +
		"DM: Dispersion measure, in pc cm⁻³.\n" +
		"Tab: one cat-alog at a time."
}

// Find sightings across every cat-alog with one UNION ALL query.
func (W WholeLitter) Sightings(Query string) ([]Sighting, error) {
	DB, err := Litterbox()
	if err != nil {
		return nil, err
	}
	var (
		Parts []string
		Args  []any
	)
	for _, K := range W.Kittens {
		S := K.Scent()
		Part := fmt.Sprintf(
			"SELECT %s AS NAME, ? AS CATALOG, %s AS P0, %s AS DM, %s AS RAJ, %s AS DECJ FROM %s",
			S.Name, S.P0, S.DM, S.RAJ, S.DECJ, S.Table)
		Args = append(Args, K.Name())
		if Where, WhereArgs := S.Where(Query); Where != "" {
			Part += " WHERE " + Where
			Args = append(Args, WhereArgs...)
		}
		Parts = append(Parts, Part)
	}
	var Found []Sighting
	err = DB.Raw(strings.Join(Parts, " UNION ALL "), Args...).Scan(&Found).Error
	return Found, err
}

func (W WholeLitter) Search(Query string) ([]Row, error) {
	Found, err := W.Sightings(Query)
	if err != nil {
		return nil, err
	}
	Rows := make([]Row, 0, len(Found))
	for _, S := range Found {
		Rows = append(Rows, Row{
			"NAME":    S.NAME.Format(),
			"CATALOG": S.CATALOG.Format(),
			"P0":      S.P0.Format("%.6g"),
			"DM":      S.DM.Format("%.2f"),
			"RAJ":     S.RAJ.Format(),
			"DECJ":    S.DECJ.Format(),
		})
	}
	return Rows, nil
}

// Full records from every cat-alog that has a match, keyed by table name.
func (W WholeLitter) Records(Query string) (any, error) {
	All := map[string]any{}
	for _, K := range W.Kittens {
		Found, err := K.Records(Query)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", K.Name(), err)
		}
		if Count(Found) > 0 {
			All[K.Scent().Table] = Found
		}
	}
	return All, nil
}

// How many records a cat-alog handed back.
func Count(Records any) int {
	switch R := Records.(type) {
	case []Pulsar:
		return len(R)
	case []RRAT:
		return len(R)
	case []FRB:
		return len(R)
	case []Magnetar:
		return len(R)
	case []LPT:
		return len(R)
	case map[string]any:
		N := 0
		for _, V := range R {
			N += Count(V)
		}
		return N
	}
	return 0
}
