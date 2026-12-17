package data

// A rotating radio transient, from the RRATalog.
type RRAT struct {
	ID int64
	Position
	NAME     NullString
	RAJ_ERR  NullFloat // Seconds of time.
	DECJ_ERR NullFloat // Arcseconds.
	DM       NullFloat // pc cm⁻³.
	DM_ERR   NullFloat
	P0       NullFloat // s.
	P0_ERR   NullFloat
	P1       NullFloat // s/s.
	P1_ERR   NullFloat
	PEPOCH   NullFloat // MJD.
	F0       NullFloat // Hz.
	F0_ERR   NullFloat
	F1       NullFloat // Hz/s.
	F1_ERR   NullFloat
	BSURF    NullFloat // G.
	EDOT     NullFloat // erg/s.
	AGE      NullFloat // yr.
	RATE     NullFloat // Bursts per hour.
	S1400    NullFloat // mJy.
	W50      NullFloat // ms.
	REF      NullString
}

// The RRATalog: RRATs, the cats that only meow once in a while.
type RRATs struct{}

func (RRATs) Name() string { return "RRATs" }
func (RRATs) Noun() string { return "RRATs" }

func (RRATs) Columns() []Column {
	return []Column{
		{"NAME", "Name", 14},
		{"P0", "P", 14},
		{"P1", "Ṗ", 11},
		{"DM", "DM", 10},
		{"RAJ", "RA", 13},
		{"DECJ", "Dec", 13},
		{"RATE", "Rate", 9},
	}
}

func (RRATs) Legend() string {
	return "P: Period, in seconds.\n" +
		"Ṗ: Period derivative.\n" +
		"DM: Dispersion measure, in pc cm⁻³.\n" +
		"Rate: Bursts per hour."
}

func (RRATs) Scent() Scent {
	return Scent{Table: "rrats", Match: []string{"NAME"}, Name: "NAME", P0: "P0", DM: "DM", RAJ: "RAJ", DECJ: "DECJ"}
}

func (RRATs) Records(Query string) (any, error) {
	Found := make([]RRAT, 0)
	err := Sniff(RRATs{}.Scent(), &Found, Query)
	return Found, err
}

func (R RRATs) Search(Query string) ([]Row, error) {
	Found, err := R.Records(Query)
	if err != nil {
		return nil, err
	}
	var Rows []Row
	for _, X := range Found.([]RRAT) {
		Rows = append(Rows, Row{
			"NAME": X.NAME.Format(),
			"P0":   X.P0.Format("%f"),
			"P1":   X.P1.Format("%.3e"),
			"DM":   X.DM.Format("%.2f"),
			"RAJ":  X.RAJ.Format(),
			"DECJ": X.DECJ.Format(),
			"RATE": X.RATE.Format("%.1f"),
		})
	}
	return Rows, nil
}
