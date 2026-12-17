package prey

import (
	"math"
	"os"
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

// The TNS fixture is synthetic: it has the shape of the public objects CSV, not its contents.
func TestParseTNS(T *testing.T) {
	FRBs, Version, err := ParseTNS(Open(T, "tns_public_objects.csv"))
	if err != nil {
		T.Fatal(err)
	}
	if Version != "2026-12-17 00:00:00" {
		T.Errorf("version: got %q", Version)
	}
	if len(FRBs) != 2 {
		T.Fatalf("got %d FRBs, want 2 (and no supernovae)", len(FRBs))
	}
	F := FRBs[0]
	if F.NAME.String != "FRB 20180916B" || F.INTERNAL_NAMES.String != "FRB180916.J0158+65" {
		T.Errorf("name: got %q / %q", F.NAME.String, F.INTERNAL_NAMES.String)
	}
	Near(T, "RAJD", F.RAJD, 29.50312, 1e-9)
	if F.RAJ.String != "01:58:00.75" {
		T.Errorf("RAJ: got %q", F.RAJ.String)
	}
	if F.REPORTING_GROUP.String != "CHIME" {
		T.Errorf("reporting group: got %q", F.REPORTING_GROUP.String)
	}
}

func TestTNSMarker(T *testing.T) {
	Got := TNSMarker(TNS{BotID: "123", BotName: "koshka"})
	if Got != `tns_marker{"tns_id": "123", "type": "bot", "name": "koshka"}` {
		T.Errorf("got %s", Got)
	}
}

func TestParseLPTs(T *testing.T) {
	LPTs, err := ParseLPTs(strings.NewReader(string(LPTList)))
	if err != nil {
		T.Fatal(err)
	}
	if len(LPTs) < 10 {
		T.Errorf("only %d LPTs", len(LPTs))
	}
	for _, L := range LPTs {
		if !L.P0.Valid || !L.RAJD.Valid || !L.YEAR.Valid || !L.REF.Valid {
			T.Errorf("%s is missing its period, position, year or reference", L.NAME.String)
		}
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
