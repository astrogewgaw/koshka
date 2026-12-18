package data

// A magnetar, from the McGill Online Magnetar Catalog.
type Magnetar struct {
	ID int64
	Position
	NAME     NullString
	P0       NullFloat // s.
	P0_ERR   NullFloat
	P1       NullFloat // s/s.
	P1_ERR   NullFloat
	BSURF    NullFloat // G.
	EDOT     NullFloat // erg/s.
	AGE      NullFloat // yr.
	DIST     NullFloat // kpc.
	DIST_ERR NullFloat
	FLUX     NullFloat // Unabsorbed 2–10 keV flux, erg/s/cm².
	LUMIN    NullFloat // 2–10 keV luminosity, erg/s.
	ASSOC    NullString
	OPTIR    NullString // Optical/IR counterpart?
	BANDS    NullString // Bands detected in: R(adio), O(ptical), I(R), X, H(ard X), G(amma).
	ACTIVITY NullString // B(ursts), O(utbursts), G(litches), T(ransient).
	REF      NullString
}

// The McGill Online Magnetar Catalog: the big cats.
type Magnetars struct{}

func (Magnetars) Name() string { return "Magnetars" }
func (Magnetars) Noun() string { return "magnetars" }

func (Magnetars) Columns() []Column {
	return []Column{
		{"NAME", "Name", 26},
		{"P0", "P", 11},
		{"P1", "Ṗ", 10},
		{"BSURF", "B", 10},
		{"AGE", "Age", 10},
		{"DIST", "Dist", 7},
		{"ASSOC", "Assoc", 14},
	}
}

func (Magnetars) Legend() string {
	return "P: Period, in seconds.\n" +
		"Ṗ: Period derivative.\n" +
		"B: Surface magnetic field, in G.\n" +
		"Age: Characteristic age, in years.\n" +
		"Dist: Distance, in kpc."
}

func (Magnetars) Scent() Scent {
	return Scent{Table: "magnetars", Match: []string{"NAME", "ASSOC"}, Name: "NAME", P0: "P0", DM: "NULL", RAJ: "RAJ", DECJ: "DECJ"}
}

func (Magnetars) Records(Query string) (any, error) {
	Found := make([]Magnetar, 0)
	err := Sniff(Magnetars{}.Scent(), &Found, Query)
	return Found, err
}

func (M Magnetars) Search(Query string) ([]Row, error) {
	Found, err := M.Records(Query)
	if err != nil {
		return nil, err
	}
	var Rows []Row
	for _, X := range Found.([]Magnetar) {
		Rows = append(Rows, Row{
			"NAME":  X.NAME.Format(),
			"P0":    X.P0.Format("%.5f"),
			"P1":    X.P1.Format("%.2e"),
			"BSURF": X.BSURF.Format("%.2e"),
			"AGE":   X.AGE.Format("%.2e"),
			"DIST":  X.DIST.Format("%.1f"),
			"ASSOC": X.ASSOC.Format(),
		})
	}
	return Rows, nil
}
