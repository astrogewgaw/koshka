package prey

import (
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/astrogewgaw/koshka/data"
)

func Open(T *testing.T, Name string) *os.File {
	T.Helper()
	F, err := os.Open("testdata/" + Name)
	if err != nil {
		T.Fatal(err)
	}
	T.Cleanup(func() { F.Close() })
	return F
}

func Near(T *testing.T, What string, Got data.NullFloat, Want, RelTol float64) {
	T.Helper()
	if !Got.Valid {
		T.Errorf("%s: missing, want %g", What, Want)
		return
	}
	if math.Abs(Got.Float64-Want) > RelTol*math.Abs(Want) {
		T.Errorf("%s: got %g, want %g", What, Got.Float64, Want)
	}
}

func TestParsePsrcat(T *testing.T) {
	Pulsars, Version, err := ParsePsrcat(Open(T, "psrcat.db"))
	if err != nil {
		T.Fatal(err)
	}
	if Version != "2.9.0" {
		T.Errorf("version: got %q", Version)
	}
	if len(Pulsars) != 3 {
		T.Fatalf("got %d pulsars, want 3", len(Pulsars))
	}
	ByName := map[string]data.Pulsar{}
	for _, P := range Pulsars {
		ByName[P.PSRJ.String] = P
	}

	// These values match the psrqpy-built database Кошка shipped before.
	P := ByName["J0002+6216"]
	Near(T, "P0", P.P0, 0.11536356826797663, 1e-12)
	Near(T, "P0_ERR", P.P0_ERR, 1.3308752883520106e-12, 1e-6)
	Near(T, "P1", P.P1, 5.9670325903377727e-15, 1e-12)
	Near(T, "F0_ERR", P.F0_ERR, 1e-10, 1e-9)
	Near(T, "F1_ERR", P.F1_ERR, 5e-18, 1e-9)
	Near(T, "RAJ_ERR", P.RAJ_ERR, 0.02, 1e-9)
	Near(T, "GL", P.GL, 117.32662797474389, 1e-6)
	Near(T, "GB", P.GB, -0.073820513034820817, 1e-3)
	Near(T, "AGE", P.AGE, 306320.67333894299, 1e-9)
	Near(T, "BSURF", P.BSURF, 839582781928.55835, 1e-9)
	Near(T, "EDOT", P.EDOT, 1.5343064289991659e+35, 1e-9)
	Near(T, "DIST", P.DIST, 6.357, 1e-9)
	Near(T, "DATE", P.DATE, 2017, 0)
	if P.ASSOC.String != "GRS" || P.TYPE.String != "HE" || P.TYPE_REF.String != "wcp+18" {
		T.Errorf("assoc/type: got %q, %q, %q", P.ASSOC.String, P.TYPE.String, P.TYPE_REF.String)
	}
	if !strings.HasPrefix(P.ASSOC_ORIG.String, "GRS:4FGL_J0002.8+6217") {
		T.Errorf("ASSOC_ORIG: got %q", P.ASSOC_ORIG.String)
	}

	Crab := ByName["J0534+2200"]
	if Crab.DECJ.String != "+22:00:52.1927" {
		T.Errorf("the Crab's declination should carry its sign: got %q", Crab.DECJ.String)
	}
	if Crab.PSRB.String != "B0531+21" {
		T.Errorf("the Crab's B name: got %q", Crab.PSRB.String)
	}
	Near(T, "Crab DIST (from DIST_A)", Crab.DIST, 2.0, 1e-9)
	Near(T, "Crab DATE (from PSRB_REF)", Crab.DATE, 1968, 0)
	Near(T, "Crab F1_ERR", Crab.F1_ERR, 2e-15, 1e-9)
}

func TestLastDigitErrors(T *testing.T) {
	for _, C := range []struct {
		Value string
		Err   float64
		Want  float64
	}{
		{"8.66824782740", 10, 1e-10},
		{"-4.48354E-13", 5, 5e-18},
		{"00:02:58.17", 2, 0.02},
		{"+18:34:59", 4, 4},
		{"55806", 3, 3},
	} {
		if Got := data.LastDigitError(C.Value, C.Err); math.Abs(Got-C.Want) > 1e-9*C.Want {
			T.Errorf("LastDigitError(%q, %g) = %g, want %g", C.Value, C.Err, Got, C.Want)
		}
	}
}

func TestParseRRATalog(T *testing.T) {
	RRATs, err := ParseRRATalog(Open(T, "rratalog.html"))
	if err != nil {
		T.Fatal(err)
	}
	if len(RRATs) != 3 {
		T.Fatalf("got %d RRATs, want 3", len(RRATs))
	}
	R := RRATs[0]
	if R.NAME.String != "J0012+5431" || R.RAJ.String != "00:12:23.3" || R.DECJ.String != "+54:31:40" {
		T.Errorf("first RRAT: got %q at %q %q", R.NAME.String, R.RAJ.String, R.DECJ.String)
	}
	Near(T, "DM", R.DM, 131.3, 1e-9)
	Near(T, "DM_ERR", R.DM_ERR, 0.7, 1e-9)
	Near(T, "P0", R.P0, 3.0253007099, 1e-12)
	Near(T, "P0_ERR", R.P0_ERR, 2e-10, 1e-9)
	Near(T, "RATE", R.RATE, 2.7, 1e-9)
	if R.P1.Valid {
		T.Error("a missing Ṗ (--) should stay missing")
	}
	if !strings.HasPrefix(R.REF.String, "https://doi.org/") {
		T.Errorf("REF: got %q", R.REF.String)
	}

	Spun := RRATs[1] // J0054+6650 has a full timing solution.
	Near(T, "P1 (scaled from 1e-15)", Spun.P1, 5.5532e-15, 1e-9)
	Near(T, "BSURF (scaled from 1e12)", Spun.BSURF, 2.8e12, 1e-9)
	Near(T, "AGE (scaled from Myr)", Spun.AGE, 4.0e6, 1e-9)
}

func TestParseMcGill(T *testing.T) {
	Magnetars, err := ParseMcGill(Open(T, "mcgill.csv"))
	if err != nil {
		T.Fatal(err)
	}
	if len(Magnetars) != 4 {
		T.Fatalf("got %d magnetars, want 4", len(Magnetars))
	}
	M := Magnetars[1]
	if M.NAME.String != "4U 0142+61" {
		T.Errorf("name: got %q", M.NAME.String)
	}
	Near(T, "P0", M.P0, 8.68869249, 1e-12)
	Near(T, "P1", M.P1, 2.022e-12, 1e-9)
	Near(T, "DIST", M.DIST, 3.6, 1e-9)
	Near(T, "RAJD", M.RAJD, (1+46.0/60+22.407/3600)*15, 1e-9)
	if M.RAJ.String != "01:46:22.407" || M.DECJ.String != "+61:45:03.19" {
		T.Errorf("position: got %q %q", M.RAJ.String, M.DECJ.String)
	}
	if Magnetars[0].ASSOC.String != "SMC" {
		T.Errorf("assoc: got %q", Magnetars[0].ASSOC.String)
	}
	Near(T, "~2 kpc", Magnetars[2].DIST, 2, 1e-9)
}

// The TNS fixture is a trimmed copy of the real list of public FRBs.
func TestParseTNS(T *testing.T) {
	FRBs, Version, err := ParseTNS(Open(T, "tns_public_frbs.csv"))
	if err != nil {
		T.Fatal(err)
	}
	if Version != "2026-12-17 00:00:00" {
		T.Errorf("version: got %q", Version)
	}
	// Five rows, but FRB 20240711A was observed twice: it should only appear once.
	if len(FRBs) != 4 {
		T.Fatalf("got %d FRBs, want 4", len(FRBs))
	}
	ByName := map[string]data.FRB{}
	for _, F := range FRBs {
		ByName[F.NAME.String] = F
	}
	R3 := ByName["FRB 20180916B"]
	if R3.TNS_NAME.String != "FRB20180916B" || R3.REPEATER.String != "FRB 20180916B" {
		T.Errorf("FRB 20180916B: got %q, repeater %q", R3.TNS_NAME.String, R3.REPEATER.String)
	}
	Near(T, "DM", R3.DM, 347.76, 1e-9)
	Near(T, "RAJD", R3.RAJD, 29.17, 1e-9)
	if R3.REPORTING_GROUP.String != "CHIMEFRB" {
		T.Errorf("reporting group: got %q", R3.REPORTING_GROUP.String)
	}
	Single := ByName["FRB 20200428A"] // A one-off CHIME burst.
	if Single.REPEATER.Valid {
		T.Errorf("FRB 20200428A is not listed as a repeat, got %q", Single.REPEATER.String)
	}
	if ByName["FRB 20240711A"].REPORTING_GROUP.String != "MeerTRAP" {
		T.Error("FRB 20240711A should come from MeerTRAP")
	}
	if FRBs[0].NAME.String != "FRB 20261029A" || !FRBs[0].DM.Valid {
		T.Errorf("the first FRB: got %q", FRBs[0].NAME.String)
	}
}

func TestTNSMarker(T *testing.T) {
	for _, C := range []struct {
		Who  TNS
		Want string
	}{
		{TNS{Name: "Felis Catus"}, `tns_marker{"tns_id":0,"type":"guest","name":"Felis Catus"}`},
		{TNS{ID: 42, Name: "felis"}, `tns_marker{"tns_id":42,"type":"user","name":"felis"}`},
		{TNS{ID: 7, Type: "bot", Name: "koshka_bot"}, `tns_marker{"tns_id":7,"type":"bot","name":"koshka_bot"}`},
		{TNS{Name: `Tom "the cat"`}, `tns_marker{"tns_id":0,"type":"guest","name":"Tom \"the cat\""}`},
	} {
		if Got := TNSMarker(C.Who); Got != C.Want {
			T.Errorf("got %s, want %s", Got, C.Want)
		}
	}
}

func LPTFixtures(T *testing.T) []data.LPT {
	T.Helper()
	var Pages []LPTPage
	Main, _ := os.ReadFile("testdata/lpt/tables_1.html")
	for _, Tab := range TableLinks(Main) {
		Body, err := os.ReadFile("testdata/lpt/tables_" + Tab.Href[len("/published/tables/"):] + ".html")
		if err != nil {
			T.Fatal(err)
		}
		Pages = append(Pages, LPTPage{Name: Tab.Name, Body: Body})
	}
	// A few objects' own pages; the rest get only what the tables say.
	Objects := map[string][]byte{}
	Found, _ := filepath.Glob("testdata/lpt/ulp/*.html")
	for _, F := range Found {
		Body, _ := os.ReadFile(F)
		Objects["/published/ulp/"+strings.TrimSuffix(filepath.Base(F), ".html")] = Body
	}
	Base, _ := url.Parse(LPTURL)
	LPTs, err := ParseLPTCatalogue(Pages, Objects, Open(T, "lpt/references.html"), Base)
	if err != nil {
		T.Fatal(err)
	}
	return LPTs
}

func TestTableLinks(T *testing.T) {
	Main, _ := os.ReadFile("testdata/lpt/tables_1.html")
	Links := TableLinks(Main)
	var Names []string
	for _, L := range Links {
		Names = append(Names, L.Name)
	}
	if strings.Join(Names, ",") != "Main,Polarisation,Position" {
		T.Errorf("got tables %v", Links)
	}
}

func TestParseLPTValue(T *testing.T) {
	for _, C := range []struct {
		Text       string
		Value, Err float64
		Qualifier  string
		Low, High  float64
	}{
		{"117 ± 1", 117, 1, "", 0, 0},
		{"(3.9 ± 0.5) × 10^-13", 3.9e-13, 0.5e-13, "", 0, 0},
		{"~ (0 ± 22) × 10^-9", 0, 22e-9, "~", 0, 0},
		{"< 1.6 × 10^-7", 1.6e-7, 0, "<", 0, 0},
		{"≲ 3.6 × 10^-13", 3.6e-13, 0, "≲", 0, 0},
		{"< 1400", 1400, 0, "<", 0, 0},
		{"> -1", -1, 0, ">", 0, 0},
		{"-222", -222, 0, "", 0, 0},
		{"4841.94 +0.12/-0.14", 4841.94, 0.13, "", 0, 0},
		{"-2.99 - -2.27", 0, 0, "range", -2.99, -2.27},
		{"0.40 - 9.10", 0, 0, "range", 0.40, 9.10},
		{"-61:26:10.8 ± 0.2", -(61 + 26.0/60 + 10.8/3600), 0.2, "", 0, 0},
		{"10^33", 1e33, 0, "", 0, 0},
	} {
		M := ParseLPTValue(C.Text)
		if M.QUALIFIER.String != C.Qualifier {
			T.Errorf("%q: qualifier %q, want %q", C.Text, M.QUALIFIER.String, C.Qualifier)
		}
		if C.Qualifier == "range" {
			Near(T, C.Text+" low", M.LOW, C.Low, 1e-9)
			Near(T, C.Text+" high", M.HIGH, C.High, 1e-9)
			continue
		}
		if C.Value == 0 {
			if !M.VALUE.Valid || M.VALUE.Float64 != 0 {
				T.Errorf("%q: value %v, want 0", C.Text, M.VALUE)
			}
		} else {
			Near(T, C.Text, M.VALUE, C.Value, 1e-9)
		}
		if C.Err != 0 {
			Near(T, C.Text+" error", M.ERR, C.Err, 1e-9)
		}
	}
}

func TestParseLPTCatalogue(T *testing.T) {
	LPTs := LPTFixtures(T)
	if len(LPTs) != 28 {
		T.Fatalf("got %d LPTs, want 28", len(LPTs))
	}
	ByName := map[string]data.LPT{}
	for _, L := range LPTs {
		ByName[L.NAME.String] = L
	}

	G := ByName["GLEAM-X J162759.5−523504.3"]
	if G.ALIASES.String != "GLEAM-X J162759.5-523504.3" {
		T.Errorf("the ASCII alias: got %q", G.ALIASES.String)
	}
	if !G.P0.Valid || !G.DM.Valid || !G.RAJD.Valid {
		T.Errorf("GLEAM-X J1627 is missing its period, DM or position: %+v", G)
	}
	if !strings.Contains(G.REFS.String, "Hurley-Walker et al. (2022)") {
		T.Errorf("GLEAM-X J1627's references: got %q", G.REFS.String)
	}

	A := ByName["ASKAP J142431.2-612611"]
	Near(T, "ASKAP J1424 period", A.P0, 2147.27, 1e-9)
	if A.DM.Valid || A.DM_TEXT.String != "< 1400" {
		T.Errorf("an upper limit on the DM should stay text: %v %q", A.DM, A.DM_TEXT.String)
	}
	for _, M := range A.MEASUREMENTS {
		if M.PARAMETER.String == "Right ascension" {
			Near(T, "RA in degrees", M.VALUE, (14+24.0/60+31.40/3600)*15, 1e-9)
		}
	}
	if A.RAJ.String != "14:24:31.40" || A.DECJ.String != "-61:26:10.8" {
		T.Errorf("ASKAP J1424's position from the Position table: got %q %q", A.RAJ.String, A.DECJ.String)
	}
	// The RM appears in both the Main and Polarisation tables, but is one measurement.
	RMs := 0
	for _, M := range A.MEASUREMENTS {
		if M.PARAMETER.String == "Rotation measure" {
			RMs++
			if M.REF.String == "" || M.DOI.String == "" {
				T.Errorf("the RM should carry its reference: %+v", M)
			}
		}
	}
	if RMs != 1 {
		T.Errorf("got %d RM measurements for ASKAP J1424, want 1", RMs)
	}

	// A position from both the Position table and the object's page is one measurement,
	// and the page tells us the error's unit.
	for _, M := range A.MEASUREMENTS {
		if M.PARAMETER.String == "Declination" && (M.SOURCES.String != "Position; Object page" || M.ERR_UNIT.String != "″") {
			T.Errorf("ASKAP J1424's declination: got %+v", M)
		}
	}

	// The most precise period wins the summary; every period is kept as text.
	D := ByName["ASKAP/DART J1832-0911"]
	Near(T, "ASKAP/DART J1832 period", D.P0, 2656.2412, 1e-12)
	if strings.Count(D.P0_TEXT.String, ";") != 2 || !strings.HasPrefix(D.P0_TEXT.String, "2656.2412 ± 0.0003; ") {
		T.Errorf("all three periods should be kept, the summary's first and as written: %q", D.P0_TEXT.String)
	}

	// Positions are only ever the catalogue's own: never guessed from a name.
	if S := ByName["SDSS J230641.47+244055.8"]; S.RAJ.Valid || S.DECJ.Valid {
		T.Errorf("SDSS J2306 has no position in the catalogue, but got %q %q", S.RAJ.String, S.DECJ.String)
	}

	// Values from the Polarisation table land on the same object.
	I := ByName["ILT J110160.52+552119.62"]
	if !I.LIN_POL.Valid || I.CIRC_POL_TEXT.String != "< 1.6" {
		T.Errorf("ILT J1101's polarisation: lin %v, circ %q", I.LIN_POL, I.CIRC_POL_TEXT.String)
	}
}

func TestSplitParameter(T *testing.T) {
	for H, Want := range map[string][3]string{
		"Dispersion measure (pc cm⁻³)":                               {"Dispersion measure", "pc cm⁻³", ""},
		"Mass (M☉) (primary)":                                        {"Mass", "M☉", "primary"},
		"Spectral type (secondary)":                                  {"Spectral type", "", "secondary"},
		"Orbit: semi-major axis (projected) (lsec)":                  {"Orbit: semi-major axis (projected)", "lsec", ""},
		"Orbit: radial-velocity semi-amplitude (km s⁻¹) (secondary)": {"Orbit: radial-velocity semi-amplitude", "km s⁻¹", "secondary"},
		"Period derivative":                                          {"Period derivative", "", ""},
		"Log-parabolic spectrum model, power-law term":               {"Log-parabolic spectrum model, power-law term", "", ""},
	} {
		Name, Unit, Component := SplitParameter(H)
		if Got := [3]string{Name, Unit, Component}; Got != Want {
			T.Errorf("SplitParameter(%q) = %q, want %q", H, Got, Want)
		}
	}
}

func TestLPTObjectPages(T *testing.T) {
	ByName := map[string]data.LPT{}
	for _, L := range LPTFixtures(T) {
		ByName[L.NAME.String] = L
	}
	A := ByName["AR Scorpii"]
	Find := func(L data.LPT, Parameter, Component string) []data.LPTMeasurement {
		var Found []data.LPTMeasurement
		for _, M := range L.MEASUREMENTS {
			if M.PARAMETER.String == Parameter && M.COMPONENT.String == Component {
				Found = append(Found, M)
			}
		}
		return Found
	}

	// The period is in the Main table and on the object's page: one measurement, two sources.
	P := Find(A, "Period", "")
	if len(P) != 1 || P[0].SOURCES.String != "Main; Object page" || P[0].TEXT.String != "117 ± 1" {
		T.Errorf("AR Sco's period: got %+v", P)
	}
	// Things only the object's page knows.
	Masses := Find(A, "Mass", "primary")
	if len(Masses) != 2 || Masses[0].UNIT.String != "M☉" || Masses[0].TEXT.String != "> 0.81" || Masses[0].QUALIFIER.String != ">" {
		T.Errorf("AR Sco's primary mass: got %+v", Masses)
	}
	Orbit := Find(A, "Orbit: period", "")
	if len(Orbit) != 1 {
		T.Fatalf("AR Sco's orbital period: got %+v", Orbit)
	}
	Near(T, "orbital period", Orbit[0].VALUE, 0.14853528, 1e-12)
	Near(T, "orbital period error", Orbit[0].ERR, 8e-8, 1e-9)
	if Orbit[0].REF.String != "Marsh et al. (2016)" || Orbit[0].DOI.String == "" {
		T.Errorf("the orbital period's reference: %q %q", Orbit[0].REF.String, Orbit[0].DOI.String)
	}
	if Prog := Find(A, "Progenitor", ""); len(Prog) == 0 || Prog[len(Prog)-1].DOI.String != "10.1038/nature18620" {
		T.Errorf("a reference that links straight to a DOI should keep it: %+v", Prog)
	}
	if A.RAJ.Valid {
		T.Errorf("AR Sco has no position in the catalogue, but got %q", A.RAJ.String)
	}

	// Confidence levels and frequency bands come along too.
	Banded := 0
	for _, L := range ByName {
		for _, M := range L.MEASUREMENTS {
			if M.FREQ_BAND.Valid || M.CONFIDENCE.Valid {
				Banded++
			}
		}
	}
	if Banded == 0 {
		T.Error("no measurement kept its confidence or frequency band")
	}
}

func TestGalactic(T *testing.T) {
	// The Galactic centre and the north Galactic pole.
	L, B := data.Galactic(266.40499, -28.93617)
	if math.Abs(B) > 1e-3 || math.Min(L, 360-L) > 1e-3 {
		T.Errorf("Galactic centre: got (%g, %g)", L, B)
	}
	_, B = data.Galactic(192.85948, 27.12825)
	if math.Abs(B-90) > 1e-3 {
		T.Errorf("north Galactic pole: got b = %g", B)
	}
}

func TestEquatorial(T *testing.T) {
	// The ecliptic north pole sits at RA 18h, Dec +66.56°; the vernal equinox at the origin.
	RA, Dec := data.Equatorial(0, 90)
	if math.Abs(RA-270) > 1e-6 || math.Abs(Dec-(90-23.4392911)) > 1e-6 {
		T.Errorf("ecliptic pole: got (%g, %g)", RA, Dec)
	}
	RA, Dec = data.Equatorial(0, 0)
	if math.Abs(RA) > 1e-9 || math.Abs(Dec) > 1e-9 {
		T.Errorf("vernal equinox: got (%g, %g)", RA, Dec)
	}
	RA, Dec = data.Equatorial(90, 0)
	if math.Abs(RA-90) > 1e-9 || math.Abs(Dec-23.4392911) > 1e-9 {
		T.Errorf("summer solstice: got (%g, %g)", RA, Dec)
	}
}
