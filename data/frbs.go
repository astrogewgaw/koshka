package data

// A fast radio burst, from the Transient Name Server's list of public FRBs.
type FRB struct {
	ID int64
	Position
	OBJID                 int64
	NAME                  NullString // The TNS name, e.g. "FRB 20180916B".
	TNS_NAME              NullString // The same, as TNS writes it: "FRB20180916B".
	REPEATER              NullString // The repeating source this burst comes from, e.g. "FRB 20180916B".
	RA_ERR                NullFloat  // Degrees.
	DEC_ERR               NullFloat  // Degrees.
	DISCOVERY_DATE        NullString
	DISCOVERY_JD          NullFloat
	REPORTING_GROUP       NullString
	DATA_SOURCE_GROUP     NullString
	INSTRUMENT            NullString
	REDSHIFT              NullFloat
	HOST_REDSHIFT         NullFloat
	DM                    NullFloat // pc cm⁻³.
	DM_ERR                NullFloat
	GALACTIC_MAX_DM       NullFloat // The Milky Way's contribution, along this line of sight.
	GALACTIC_MAX_DM_MODEL NullString
	SNR                   NullFloat
	FLUX                  NullFloat
	FLUX_ERR              NullFloat
	FLUX_UNITS            NullString
	FLUENCE               NullFloat
	FLUENCE_ERR           NullFloat
	FLUENCE_UNITS         NullString
	BURST_WIDTH           NullFloat
	BURST_WIDTH_ERR       NullFloat
	BURST_WIDTH_UNITS     NullString
	SCATTERING_TIME       NullFloat
	SCATTERING_TIME_ERR   NullFloat
	SCATTERING_TIME_UNITS NullString
	RM                    NullFloat
	RM_ERR                NullFloat
	RM_UNITS              NullString
	FRAC_LIN_POL          NullFloat
	FRAC_LIN_POL_ERR      NullFloat
	FRAC_CIRC_POL         NullFloat
	FRAC_CIRC_POL_ERR     NullFloat
	REF_FREQ              NullFloat
	REF_FREQ_UNITS        NullString
	INST_BANDWIDTH        NullFloat
	INST_BANDWIDTH_UNITS  NullString
	SAMPLING_TIME         NullFloat
	SAMPLING_TIME_UNITS   NullString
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
	return "DM: Dispersion measure, in pc cm⁻³.\n" +
		"RA/Dec: J2000 position.\n" +
		"Repeater: the source, if it repeats.\n" +
		"Names follow the TNS."
}

func (FRBs) Scent() Scent {
	return Scent{Table: "frbs", Match: []string{"NAME", "TNS_NAME", "REPEATER"}, Name: "NAME", P0: "NULL", DM: "DM", RAJ: "RAJ", DECJ: "DECJ"}
}

func (FRBs) Records(Query string) (any, error) {
	Found := make([]FRB, 0)
	err := Sniff(FRBs{}.Scent(), &Found, Query)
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
