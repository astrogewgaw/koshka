package data

// A fast radio burst, from the Transient Name Server.
type FRB struct {
	ID int64
	Position
	NAME            NullString // The TNS name, e.g. "FRB 20180916B".
	INTERNAL_NAMES  NullString // What the discoverers called it.
	DISCOVERY_DATE  NullString
	REPORTING_GROUP NullString
	SOURCE_GROUP    NullString
	REDSHIFT        NullFloat
	DM              NullFloat // pc cm⁻³, when TNS has it.
	DM_ERR          NullFloat
	REPEATER        NullString // The name of the repeater this burst comes from, if any.
}

// Fast radio bursts: the cats that dart past before you can blink.
type FRBs struct{}

func (FRBs) Name() string { return "FRBs" }
func (FRBs) Noun() string { return "FRBs" }

func (FRBs) Columns() []Column {
	return []Column{
		{"NAME", "Name", 16},
		{"DISCOVERY_DATE", "Discovered", 12},
		{"DM", "DM", 9},
		{"RAJ", "RA", 13},
		{"DECJ", "Dec", 13},
		{"REPORTING_GROUP", "Reported by", 14},
		{"REPEATER", "Repeater", 16},
	}
}

func (FRBs) Legend() string {
	return "DM: Dispersion Measure, in pc per cm³\n" +
		"RA/Dec: J2000 position of the burst.\n" +
		"Repeater: the repeating source, if any.\n" +
		"Names follow the TNS."
}

func (FRBs) Records(Query string) (any, error) {
	Found := make([]FRB, 0)
	err := Sniff(&FRB{}, &Found, Query, "NAME", "INTERNAL_NAMES", "REPEATER")
	return Found, err
}

func (F FRBs) Search(Query string) ([]Row, error) {
	Found, err := F.Records(Query)
	if err != nil {
		return nil, err
	}
	var Rows []Row
	for _, X := range Found.([]FRB) {
		Date := X.DISCOVERY_DATE.Format()
		if len(Date) > 10 {
			Date = Date[:10]
		}
		Rows = append(Rows, Row{
			"NAME":            X.NAME.Format(),
			"DISCOVERY_DATE":  Date,
			"DM":              X.DM.Format("%.1f"),
			"RAJ":             X.RAJ.Format(),
			"DECJ":            X.DECJ.Format(),
			"REPORTING_GROUP": X.REPORTING_GROUP.Format(),
			"REPEATER":        X.REPEATER.Format(),
		})
	}
	return Rows, nil
}
