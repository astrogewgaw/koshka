package prey

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"math"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/astrogewgaw/koshka/data"
)

const ATNFURL = "https://www.atnf.csiro.au/research/pulsar/psrcat/downloads/psrcat_pkg.tar.gz"

func HuntATNF(ctx context.Context, T Tracks) (*Catch, error) {
	Tarball, err := PounceURL(ctx, T, ATNFURL)
	if err != nil {
		return nil, err
	}
	DB, err := DigOut(Tarball, "psrcat.db")
	if err != nil {
		return nil, err
	}
	Pulsars, Version, err := ParsePsrcat(bytes.NewReader(DB))
	if err != nil {
		return nil, err
	}
	return &Catch{
		Catalog: "pulsars",
		Model:   &data.Pulsar{},
		Rows:    Pulsars,
		Count:   len(Pulsars),
		Source:  ATNFURL,
		Version: Version,
	}, nil
}

// Dig a single file out of a gzipped tarball.
func DigOut(Tarball []byte, Name string) ([]byte, error) {
	Gz, err := gzip.NewReader(bytes.NewReader(Tarball))
	if err != nil {
		return nil, err
	}
	Tr := tar.NewReader(Gz)
	for {
		Hdr, err := Tr.Next()
		if err == io.EOF {
			return nil, fmt.Errorf("no %s in the tarball", Name)
		}
		if err != nil {
			return nil, err
		}
		if Hdr.Name == Name || strings.HasSuffix(Hdr.Name, "/"+Name) {
			return io.ReadAll(Tr)
		}
	}
}

// Which Pulsar field holds each psrcat parameter, found by name.
var pulsarFields = func() map[string]int {
	Fields := map[string]int{}
	Type := reflect.TypeFor[data.Pulsar]()
	for i := range Type.NumField() {
		Fields[Type.Field(i).Name] = i
	}
	return Fields
}()

var (
	nullFloatType  = reflect.TypeFor[data.NullFloat]()
	nullStringType = reflect.TypeFor[data.NullString]()
)

func setField(P *data.Pulsar, Name string, Value string) bool {
	i, ok := pulsarFields[Name]
	if !ok {
		return false
	}
	F := reflect.ValueOf(P).Elem().Field(i)
	switch F.Type() {
	case nullStringType:
		F.Set(reflect.ValueOf(data.SomeString(Value)))
	case nullFloatType:
		F.Set(reflect.ValueOf(data.MaybeFloat(strings.ReplaceAll(strings.ReplaceAll(Value, "D", "E"), "d", "e"))))
	default:
		return false
	}
	return true
}

func isNumber(S string) bool {
	_, err := strconv.ParseFloat(S, 64)
	return err == nil
}

// Parse psrcat.db: blocks of "KEY value [error] [reference]" lines, split by "@---" lines.
// Errors are given in units of the last digit of the value.
func ParsePsrcat(R io.Reader) ([]data.Pulsar, string, error) {
	var (
		Pulsars []data.Pulsar
		Version string
		Current data.Pulsar
		Seen    = map[string]bool{}
		Started bool
	)
	Flush := func() {
		if Current.PSRJ.Valid || Current.PSRB.Valid {
			Derive(&Current)
			Pulsars = append(Pulsars, Current)
		}
		Current, Seen, Started = data.Pulsar{}, map[string]bool{}, false
	}

	Scanner := bufio.NewScanner(R)
	Scanner.Buffer(make([]byte, 1<<20), 1<<20)
	for Scanner.Scan() {
		Line := strings.TrimRight(Scanner.Text(), " \t\r")
		switch {
		case strings.HasPrefix(Line, "#CATALOGUE"):
			Version = strings.TrimSpace(strings.TrimPrefix(Line, "#CATALOGUE"))
			continue
		case strings.HasPrefix(Line, "@"):
			Flush()
			continue
		case Line == "" || strings.HasPrefix(Line, "#"):
			continue
		}

		Tokens := strings.Fields(Line)
		Key := strings.ToUpper(Tokens[0])
		if Seen[Key] || len(Tokens) < 2 {
			continue // Keep the first value of a repeated parameter.
		}
		Seen[Key], Started = true, true

		Value := Tokens[1]
		if _, ok := pulsarFields[Key]; !ok {
			continue
		}
		setField(&Current, Key, Value)

		var Err, Ref string
		switch {
		case len(Tokens) >= 4:
			Err, Ref = Tokens[2], Tokens[3]
		case len(Tokens) == 3 && isNumber(Tokens[2]):
			Err = Tokens[2]
		case len(Tokens) == 3:
			Ref = Tokens[2]
		}
		if Err != "" {
			if E, err := strconv.ParseFloat(Err, 64); err == nil {
				setField(&Current, Key+"_ERR", strconv.FormatFloat(data.LastDigitError(Value, E), 'g', -1, 64))
			}
		}
		if Ref != "" {
			setField(&Current, Key+"_REF", Ref)
		}
	}
	if err := Scanner.Err(); err != nil {
		return nil, "", err
	}
	if Started {
		Flush()
	}
	if len(Pulsars) == 0 {
		return nil, "", fmt.Errorf("found no pulsars in psrcat.db")
	}
	for i := range Pulsars {
		Pulsars[i].ID = int64(i + 1)
	}
	return Pulsars, Version, nil
}

var refYear = regexp.MustCompile(`(\d{2})[a-z]?$`)

// The year a reference was published, from its code: "cwp+17" → 2017, "cn95" → 1995.
func RefYear(Ref string) (float64, bool) {
	M := refYear.FindStringSubmatch(strings.TrimSpace(Ref))
	if M == nil {
		return 0, false
	}
	Y, _ := strconv.Atoi(M[1])
	if Y >= 60 {
		return float64(1900 + Y), true
	}
	return float64(2000 + Y), true
}

// Split "GRS:4FGL_J0002.8+6217[fermi21],XRS:..." or "HE[cdt69,fhm+69]" into the
// first kind ("GRS", "HE") and its references.
func firstKind(S string) (Kind, Refs string) {
	First := S
	if i := strings.Index(S, "],"); i >= 0 {
		First = S[:i+1]
	}
	Refs = ""
	if i := strings.Index(First, "["); i >= 0 {
		Refs = strings.TrimSuffix(First[i+1:], "]")
		First = First[:i]
	}
	if i := strings.Index(First, ":"); i >= 0 {
		First = First[:i]
	}
	return First, Refs
}

const (
	secondsPerYear  = 365.25 * 86400
	momentOfInertia = 1e45 // g cm².
)

// Work out the quantities psrcat derives, where the catalogue does not give them.
func Derive(P *data.Pulsar) {
	if P.PSRJ.Valid {
		P.JNAME = P.PSRJ
		P.JNAME_REF = P.PSRJ_REF
	}
	switch {
	case P.PSRJ.Valid:
		P.NAME, P.NAME_REF = P.PSRJ, P.PSRJ_REF
	case P.PSRB.Valid:
		P.NAME, P.NAME_REF = P.PSRB, P.PSRB_REF
	}
	for _, Ref := range []data.NullString{P.PSRJ_REF, P.PSRB_REF} {
		if Y, ok := RefYear(Ref.String); Ref.Valid && ok && !P.DATE.Valid {
			P.DATE = data.Some(Y)
		}
	}

	// Spin: periods from frequencies, or the other way round.
	switch {
	case P.F0.Valid && !P.P0.Valid && P.F0.Float64 != 0:
		F := P.F0.Float64
		P.P0 = data.Some(1 / F)
		if P.F0_ERR.Valid {
			P.P0_ERR = data.Some(P.F0_ERR.Float64 / (F * F))
		}
		if P.F1.Valid && !P.P1.Valid {
			P.P1 = data.Some(-P.F1.Float64 / (F * F))
			if P.F1_ERR.Valid && P.F0_ERR.Valid {
				P.P1_ERR = data.Some(math.Hypot(
					2*P.F1.Float64*P.F0_ERR.Float64/(F*F*F),
					P.F1_ERR.Float64/(F*F)))
			}
		}
	case P.P0.Valid && !P.F0.Valid && P.P0.Float64 != 0:
		Per := P.P0.Float64
		P.F0 = data.Some(1 / Per)
		if P.P0_ERR.Valid {
			P.F0_ERR = data.Some(P.P0_ERR.Float64 / (Per * Per))
		}
		if P.P1.Valid && !P.F1.Valid {
			P.F1 = data.Some(-P.P1.Float64 / (Per * Per))
			if P.P1_ERR.Valid && P.P0_ERR.Valid {
				P.F1_ERR = data.Some(math.Hypot(
					2*P.P1.Float64*P.P0_ERR.Float64/(Per*Per*Per),
					P.P1_ERR.Float64/(Per*Per)))
			}
		}
	}

	// Position: some pulsars only have ecliptic coordinates.
	if !(P.RAJ.Valid && P.DECJ.Valid) && P.ELONG.Valid && P.ELAT.Valid {
		RA, Dec := data.Equatorial(P.ELONG.Float64, P.ELAT.Float64)
		Pos := data.PositionFromDegrees(RA, Dec)
		P.RAJ, P.DECJ = Pos.RAJ, Pos.DECJ
	}
	if P.DECJ.Valid && !strings.HasPrefix(P.DECJ.String, "-") && !strings.HasPrefix(P.DECJ.String, "+") {
		P.DECJ.String = "+" + P.DECJ.String // Northern declinations always get their sign.
	}
	if P.RAJ.Valid && P.DECJ.Valid {
		if Pos, err := data.PositionFromSexagesimal(P.RAJ.String, P.DECJ.String); err == nil {
			P.RAJD, P.DECJD = Pos.RAJD, Pos.DECJD
			if !P.GL.Valid || !P.GB.Valid {
				P.GL, P.GB = Pos.GL, Pos.GB
			}
			if P.RAJ_ERR.Valid {
				P.RAJD_ERR = data.Some(P.RAJ_ERR.Float64 * 15 / 3600)
			}
			if P.DECJ_ERR.Valid {
				P.DECJD_ERR = data.Some(P.DECJ_ERR.Float64 / 3600)
			}
		}
	}
	if P.DM.Valid && P.GB.Valid {
		P.DMSINB = data.Some(P.DM.Float64 * math.Sin(P.GB.Float64*math.Pi/180))
	}

	// Distances: an independent estimate wins over the DM-based one.
	switch {
	case P.DIST_A.Valid:
		P.DIST, P.DIST1 = P.DIST_A, P.DIST_A
	default:
		P.DIST, P.DIST1 = P.DIST_DM, P.DIST_DM1
	}

	// Spin-down quantities.
	if P.P0.Valid && P.P1.Valid && P.P0.Float64 > 0 && P.P1.Float64 > 0 {
		Per, Pdot := P.P0.Float64, P.P1.Float64
		P.AGE = data.Some(Per / (2 * Pdot) / secondsPerYear)
		P.BSURF = data.Some(3.2e19 * math.Sqrt(Per*Pdot))
		P.EDOT = data.Some(4 * math.Pi * math.Pi * momentOfInertia * Pdot / (Per * Per * Per))
		if P.DIST.Valid && P.DIST.Float64 > 0 {
			P.EDOTD2 = data.Some(P.EDOT.Float64 / (P.DIST.Float64 * P.DIST.Float64))
		}
	}

	// Associations, types and binary companions: the first kind, and its references.
	for _, Pair := range []struct {
		Raw, Kind, Orig, Ref *data.NullString
	}{
		{&P.ASSOC, &P.ASSOC, &P.ASSOC_ORIG, &P.ASSOC_REF},
		{&P.TYPE, &P.TYPE, &P.TYPE_ORIG, &P.TYPE_REF},
		{&P.BINCOMP, &P.BINCOMP, &P.BINCOMP_ORIG, nil},
	} {
		if !Pair.Raw.Valid {
			continue
		}
		Raw := Pair.Raw.String
		Kind, Refs := firstKind(Raw)
		*Pair.Orig = data.SomeString(Raw)
		*Pair.Kind = data.SomeString(Kind)
		if Pair.Ref != nil && Refs != "" {
			*Pair.Ref = data.SomeString(Refs)
		}
	}
}
