package data

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Helpers for reading the sky, the way cats stare out of windows at night.

func Some(F float64) NullFloat {
	var NF NullFloat
	NF.Float64, NF.Valid = F, true
	return NF
}

func SomeString(S string) NullString {
	var NS NullString
	NS.String, NS.Valid = S, S != ""
	return NS
}

// Parse a float that may be missing ("", "--", "...", "*").
func MaybeFloat(S string) NullFloat {
	S = strings.TrimSpace(S)
	F, err := strconv.ParseFloat(S, 64)
	if err != nil || math.IsNaN(F) || math.IsInf(F, 0) {
		return NullFloat{}
	}
	return Some(F)
}

// Scale an uncertainty quoted in units of the last digit of a value:
// ("8.66824782740", 10) → 1e-10, and ("-4.48354E-13", 5) → 5e-18.
func LastDigitError(Value string, Err float64) float64 {
	Mantissa, Exponent := Value, 0
	if i := strings.IndexAny(Value, "eEdD"); i >= 0 {
		Mantissa = Value[:i]
		Exponent, _ = strconv.Atoi(Value[i+1:])
	}
	// For sexagesimal values only the last field counts.
	if i := strings.LastIndex(Mantissa, ":"); i >= 0 {
		Mantissa = Mantissa[i+1:]
	}
	Decimals := 0
	if i := strings.Index(Mantissa, "."); i >= 0 {
		Decimals = len(Mantissa) - i - 1
	}
	return Err * math.Pow10(Exponent-Decimals)
}

// Parse a measurement written as "3.0253007099(2)": a value with its error in the last digits.
func Measure(S string) (Value string, Err NullFloat) {
	S = strings.TrimSpace(S)
	Open := strings.Index(S, "(")
	if Open < 0 || !strings.HasSuffix(S, ")") {
		return S, NullFloat{}
	}
	Value = strings.TrimSpace(S[:Open])
	E, err := strconv.ParseFloat(S[Open+1:len(S)-1], 64)
	if err != nil {
		return Value, NullFloat{}
	}
	return Value, Some(LastDigitError(Value, E))
}

// Parse "hh:mm:ss.s" or "dd:mm:ss.s" (colons or spaces) into decimal hours or degrees.
func Sexagesimal(S string) (float64, error) {
	S = strings.TrimSpace(strings.ReplaceAll(S, "−", "-"))
	if S == "" {
		return 0, fmt.Errorf("empty coordinate")
	}
	Sign := 1.0
	switch S[0] {
	case '-':
		Sign, S = -1, S[1:]
	case '+':
		S = S[1:]
	}
	Parts := strings.FieldsFunc(S, func(R rune) bool { return R == ':' || R == ' ' })
	if len(Parts) == 0 || len(Parts) > 3 {
		return 0, fmt.Errorf("cannot read coordinate %q", S)
	}
	Total, Scale := 0.0, 1.0
	for _, Part := range Parts {
		F, err := strconv.ParseFloat(Part, 64)
		if err != nil {
			return 0, fmt.Errorf("cannot read coordinate %q: %w", S, err)
		}
		Total += F / Scale
		Scale *= 60
	}
	return Sign * Total, nil
}

// Write decimal hours or degrees as "hh:mm:ss.ss"; Signed adds a "+" for declinations.
func ToSexagesimal(F float64, Signed bool) string {
	Sign := ""
	if F < 0 {
		Sign, F = "-", -F
	} else if Signed {
		Sign = "+"
	}
	Whole := math.Floor(F)
	Minutes := math.Floor((F - Whole) * 60)
	Seconds := ((F-Whole)*60 - Minutes) * 60
	if Seconds >= 59.995 {
		Seconds, Minutes = 0, Minutes+1
	}
	if Minutes >= 60 {
		Minutes, Whole = 0, Whole+1
	}
	return fmt.Sprintf("%s%02.0f:%02.0f:%05.2f", Sign, Whole, Minutes, Seconds)
}

// The J2000 equatorial → Galactic rotation (Hipparcos, ESA 1997).
var galacticRotation = [3][3]float64{
	{-0.0548755604162154, -0.8734370902348850, -0.4838350155487132},
	{+0.4941094278755837, -0.4448296299600112, +0.7469822444972189},
	{-0.8676661490190047, -0.1980763734312015, +0.4559837761750669},
}

// Convert J2000 right ascension and declination (degrees) to Galactic longitude and latitude (degrees).
func Galactic(RA, Dec float64) (L, B float64) {
	A, D := RA*math.Pi/180, Dec*math.Pi/180
	X := [3]float64{math.Cos(D) * math.Cos(A), math.Cos(D) * math.Sin(A), math.Sin(D)}
	var G [3]float64
	for i := range 3 {
		for j := range 3 {
			G[i] += galacticRotation[i][j] * X[j]
		}
	}
	L = math.Atan2(G[1], G[0]) * 180 / math.Pi
	if L < 0 {
		L += 360
	}
	B = math.Asin(max(-1, min(1, G[2]))) * 180 / math.Pi
	return L, B
}

// The obliquity of the ecliptic at J2000, in degrees.
const obliquity = 23.4392911

// Convert ecliptic longitude and latitude (degrees) to J2000 right ascension and declination (degrees).
func Equatorial(ELong, ELat float64) (RA, Dec float64) {
	L, B, E := ELong*math.Pi/180, ELat*math.Pi/180, obliquity*math.Pi/180
	Dec = math.Asin(math.Sin(B)*math.Cos(E) + math.Cos(B)*math.Sin(E)*math.Sin(L))
	RA = math.Atan2(math.Sin(L)*math.Cos(E)-math.Tan(B)*math.Sin(E), math.Cos(L)) * 180 / math.Pi
	if RA < 0 {
		RA += 360
	}
	return RA, Dec * 180 / math.Pi
}

// Where a cat-alog entry sits on the sky, in every form the tables want.
type Position struct {
	RAJ, DECJ   NullString // Sexagesimal.
	RAJD, DECJD NullFloat  // Degrees.
	GL, GB      NullFloat  // Galactic, in degrees.
}

// Work out a position from sexagesimal RA (hours) and Dec (degrees).
func PositionFromSexagesimal(RAJ, DECJ string) (Position, error) {
	H, err := Sexagesimal(RAJ)
	if err != nil {
		return Position{}, err
	}
	D, err := Sexagesimal(DECJ)
	if err != nil {
		return Position{}, err
	}
	P := PositionFromDegrees(H*15, D)
	P.RAJ, P.DECJ = SomeString(strings.TrimSpace(RAJ)), SomeString(strings.TrimSpace(DECJ))
	return P, nil
}

// Work out a position from RA and Dec in degrees.
func PositionFromDegrees(RA, Dec float64) Position {
	L, B := Galactic(RA, Dec)
	return Position{
		RAJ:   SomeString(ToSexagesimal(RA/15, false)),
		DECJ:  SomeString(ToSexagesimal(Dec, true)),
		RAJD:  Some(RA),
		DECJD: Some(Dec),
		GL:    Some(L),
		GB:    Some(B),
	}
}
