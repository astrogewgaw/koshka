package data

import "fmt"

// A long-period radio transient, from the LPT catalogue. Each object gets one
// summary row, built from the most precise value reported for each parameter,
// and every value from every table, with its reference, is kept in Measurements.
type LPT struct {
	ID int64
	Position
	NAME       NullString
	ALIASES    NullString // Other ways to write the name, e.g. with ASCII minus signs.
	URL        NullString // The object's page in the LPT catalogue.
	PROGENITOR NullString // What it is thought to be, e.g. "WD pulsar" or "NS?".
	RAJ_ERR    NullFloat  // As the catalogue gives it, without units.
	DECJ_ERR   NullFloat

	P0            NullFloat // s.
	P0_ERR        NullFloat
	P0_TEXT       NullString // Every reported value, as written: "4752 ± 468; 4841.94 +0.12/-0.14".
	P1            NullFloat
	P1_ERR        NullFloat
	P1_TEXT       NullString
	DM            NullFloat // pc cm⁻³.
	DM_ERR        NullFloat
	DM_TEXT       NullString
	DIST          NullFloat // kpc.
	DIST_ERR      NullFloat
	DIST_TEXT     NullString
	RM            NullFloat // rad m⁻².
	RM_ERR        NullFloat
	RM_TEXT       NullString
	SPINDX        NullFloat
	SPINDX_ERR    NullFloat
	SPINDX_TEXT   NullString
	CIRC_POL      NullFloat // %.
	CIRC_POL_ERR  NullFloat
	CIRC_POL_TEXT NullString
	LIN_POL       NullFloat // %.
	LIN_POL_ERR   NullFloat
	LIN_POL_TEXT  NullString
	TOT_POL       NullFloat // %.
	TOT_POL_ERR   NullFloat
	TOT_POL_TEXT  NullString

	REFS         NullString       // Every reference, e.g. "Hurley-Walker et al. (2022); ...".
	MEASUREMENTS []LPTMeasurement `gorm:"foreignKey:LPTID"`
}

// One value of one parameter of an LPT, as one paper reported it.
type LPTMeasurement struct {
	ID        int64      `json:"-"`
	LPTID     int64      `json:"-"`
	TAB       NullString // Which table (tab) of the LPT catalogue it came from.
	PARAMETER NullString // E.g. "Period".
	UNIT      NullString // E.g. "s".
	TEXT      NullString // As written, e.g. "(3.9 ± 0.5) × 10^-13".
	QUALIFIER NullString // "<", ">", "~", "≲", "≳" or "range"; empty for a plain value.
	VALUE     NullFloat
	ERR       NullFloat // Symmetric error, or the mean of the two asymmetric ones.
	ERR_UP    NullFloat
	ERR_DOWN  NullFloat
	LOW       NullFloat // The ends of a range, like "60 - 90".
	HIGH      NullFloat
	REF       NullString // E.g. "Hurley-Walker et al. (2022)".
	TITLE     NullString
	DOI       NullString
}

// Long-period transients: the slowest cats in the litter.
type LPTs struct{}

func (LPTs) Name() string { return "LPTs" }
func (LPTs) Noun() string { return "LPTs" }

func (LPTs) Columns() []Column {
	return []Column{
		{"NAME", "Name", 34},
		{"PROGENITOR", "Progenitor", 14},
		{"P0", "P", 11},
		{"P1", "Ṗ", 16},
		{"DM", "DM", 16},
		{"DIST", "Dist", 14},
		{"RAJ", "RA", 13},
		{"DECJ", "Dec", 13},
	}
}

func (LPTs) Legend() string {
	return "P: Period, in seconds.\n" +
		"Ṗ: Period derivative.\n" +
		"DM: Dispersion measure, in pc cm⁻³.\n" +
		"Dist: Distance, in kpc.\n" +
		"From the LPT catalogue."
}

func (LPTs) Scent() Scent {
	return Scent{Table: "lpts", Match: []string{"NAME", "ALIASES"}, Name: "NAME", P0: "P0", DM: "DM", RAJ: "RAJ", DECJ: "DECJ"}
}

// Full records, with every measurement of every LPT.
func (L LPTs) Records(Query string) (any, error) {
	Found := make([]LPT, 0)
	DB, err := Litterbox()
	if err != nil {
		return Found, err
	}
	Tx := DB.Model(&LPT{}).Preload("MEASUREMENTS")
	if Where, Args := L.Scent().Where(Query); Where != "" {
		Tx = Tx.Where(Where, Args...)
	}
	err = Tx.Order("ID").Find(&Found).Error
	return Found, err
}

func (L LPTs) Search(Query string) ([]Row, error) {
	Found := make([]LPT, 0)
	if err := Sniff(L.Scent(), &Found, Query); err != nil {
		return nil, err
	}
	var Rows []Row
	for _, X := range Found {
		Rows = append(Rows, Row{
			"NAME":       X.NAME.Format(),
			"PROGENITOR": X.PROGENITOR.Format(),
			"P0":         X.P0.Format("%.6g"),
			"P1":         Summary(X.P1, X.P1_ERR, X.P1_TEXT),
			"DM":         Summary(X.DM, X.DM_ERR, X.DM_TEXT),
			"DIST":       Summary(X.DIST, X.DIST_ERR, X.DIST_TEXT),
			"RAJ":        X.RAJ.Format(),
			"DECJ":       X.DECJ.Format(),
		})
	}
	return Rows, nil
}

// The summary value, with its error; or, failing that, the first value as written.
func Summary(V, Err NullFloat, Text NullString) string {
	switch {
	case V.Valid && Err.Valid:
		return fmt.Sprintf("%.4g ± %.2g", V.Float64, Err.Float64)
	case V.Valid:
		return fmt.Sprintf("%.4g", V.Float64)
	}
	return FirstOf(Text)
}

// The first of several values written as "a; b; c".
func FirstOf(S NullString) string {
	Text := S.Format()
	for i, R := range Text {
		if R == ';' {
			return Text[:i] + " …"
		}
	}
	return Text
}
