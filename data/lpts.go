package data

// A long-period radio transient, from Кошка's own hand-groomed list.
type LPT struct {
	ID int64
	Position
	NAME    NullString
	ALIASES NullString
	P0      NullFloat // s.
	DM      NullFloat // pc cm⁻³.
	YEAR    NullFloat // Year the discovery was published.
	REF     NullString
}

// Long-period transients: the slowest cats in the litter.
type LPTs struct{}

func (LPTs) Name() string { return "LPTs" }
func (LPTs) Noun() string { return "LPTs" }

func (LPTs) Columns() []Column {
	return []Column{
		{"NAME", "Name", 27},
		{"P0", "P", 10},
		{"DM", "DM", 8},
		{"RAJ", "RA", 13},
		{"DECJ", "Dec", 13},
		{"YEAR", "Year", 6},
		{"REF", "Reference", 26},
	}
}

func (LPTs) Legend() string {
	return "P: Period, in seconds.\n" +
		"DM: Dispersion measure, in pc cm⁻³.\n" +
		"Year: When it was published.\n" +
		"Positions are as precise as names."
}

func (LPTs) Scent() Scent {
	return Scent{Table: "lpts", Match: []string{"NAME", "ALIASES"}, Name: "NAME", P0: "P0", DM: "DM", RAJ: "RAJ", DECJ: "DECJ"}
}

func (LPTs) Records(Query string) (any, error) {
	Found := make([]LPT, 0)
	err := Sniff(LPTs{}.Scent(), &Found, Query)
	return Found, err
}

func (L LPTs) Search(Query string) ([]Row, error) {
	Found, err := L.Records(Query)
	if err != nil {
		return nil, err
	}
	var Rows []Row
	for _, X := range Found.([]LPT) {
		Rows = append(Rows, Row{
			"NAME": X.NAME.Format(),
			"P0":   X.P0.Format("%.2f"),
			"DM":   X.DM.Format("%.1f"),
			"RAJ":  X.RAJ.Format(),
			"DECJ": X.DECJ.Format(),
			"YEAR": X.YEAR.Format("%.0f"),
			"REF":  X.REF.Format(),
		})
	}
	return Rows, nil
}
