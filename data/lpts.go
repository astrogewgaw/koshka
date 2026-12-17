package data

// A long-period radio transient, from the LPT catalogue. Each object gets one
// summary row, built from the most precise value reported for each parameter,
// and every value from every table and from the object's own page, with its
// reference, is kept in Measurements. Positions are only ever the catalogue's own.
type LPT struct {
	ID int64
	Position
	NAME       NullString
	ALIASES    NullString // Other ways to write the name, e.g. with ASCII minus signs.
	URL        NullString // The object's page in the LPT catalogue.
	PROGENITOR NullString // What it is thought to be, e.g. "WD pulsar" or "NS?".
	RAJ_ERR    NullFloat  // Seconds of time, when the catalogue says so.
	DECJ_ERR   NullFloat  // Arcseconds, when the catalogue says so.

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
	ID         int64      `json:"-"`
	LPTID      int64      `json:"-"`
	PARAMETER  NullString // E.g. "Period", or "Orbit: period".
	COMPONENT  NullString // "primary" or "secondary", for a part of a binary; empty for the system.
	UNIT       NullString // E.g. "s".
	TEXT       NullString // As written, e.g. "(3.9 ± 0.5) × 10^-13".
	QUALIFIER  NullString // "<", ">", "~", "≲", "≳" or "range"; empty for a plain value.
	VALUE      NullFloat
	ERR        NullFloat  // Symmetric error, or the mean of the two asymmetric ones.
	ERR_UNIT   NullString // When the error has a unit of its own, e.g. "s" or "″" for positions.
	ERR_UP     NullFloat
	ERR_DOWN   NullFloat
	LOW        NullFloat // The ends of a range, like "60 - 90".
	HIGH       NullFloat
	CONFIDENCE NullString // E.g. "3σ", for limits.
	FREQ_BAND  NullString // E.g. "72.0 - 231.0 MHz".
	SOURCES    NullString // Where in the catalogue it appears, e.g. "Main; Object page".
	REF        NullString // E.g. "Hurley-Walker et al. (2022)".
	TITLE      NullString
	DOI        NullString
}

// Long-period transients: the slowest cats in the litter.
type LPTs struct{}

func (LPTs) Name() string { return "LPTs" }
func (LPTs) Noun() string { return "LPTs" }

func (LPTs) Columns() []Column {
	return []Column{
		{"NAME", "Name", 34},
		{"PROGENITOR", "Progenitor", 14},
		{"P0", "P", 20},
		{"P1", "Ṗ", 22},
		{"DM", "DM", 16},
		{"DIST", "Dist", 18},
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
			"P0":         FirstOf(X.P0_TEXT),
			"P1":         FirstOf(X.P1_TEXT),
			"DM":         FirstOf(X.DM_TEXT),
			"DIST":       FirstOf(X.DIST_TEXT),
			"RAJ":        X.RAJ.Format(),
			"DECJ":       X.DECJ.Format(),
		})
	}
	return Rows, nil
}

// The first of several values written as "a; b; c": the one the summary uses, as the catalogue writes it.
func FirstOf(S NullString) string {
	Text := S.Format()
	for i, R := range Text {
		if R == ';' {
			return Text[:i] + " …"
		}
	}
	return Text
}
