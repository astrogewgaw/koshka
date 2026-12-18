package prey

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strings"

	"github.com/astrogewgaw/koshka/data"
)

const McGillURL = "https://www.physics.mcgill.ca/~pulsar/magnetar/TabO1.csv"

func HuntMcGill(ctx context.Context, T Tracks) (*Catch, error) {
	Body, err := PounceURL(ctx, T, McGillURL)
	if err != nil {
		return nil, err
	}
	Magnetars, err := ParseMcGill(bytes.NewReader(Body))
	if err != nil {
		return nil, err
	}
	return &Catch{
		Catalog: "magnetars",
		Model:   &data.Magnetar{},
		Rows:    Magnetars,
		Count:   len(Magnetars),
		Source:  McGillURL,
		Version: "web",
	}, nil
}

// Read a CSV with a header row into maps keyed by column name.
func ReadCSV(R io.Reader) ([]map[string]string, error) {
	Reader := csv.NewReader(R)
	Reader.FieldsPerRecord = -1
	Reader.TrimLeadingSpace = true
	Reader.Comment = '#'
	Records, err := Reader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(Records) < 2 {
		return nil, fmt.Errorf("the CSV has no rows")
	}
	Header := Records[0]
	var Rows []map[string]string
	for _, Rec := range Records[1:] {
		Row := map[string]string{}
		for i, H := range Header {
			if i < len(Rec) {
				Row[strings.TrimSpace(H)] = strings.TrimSpace(Rec[i])
			}
		}
		Rows = append(Rows, Row)
	}
	return Rows, nil
}

// Parse the McGill Online Magnetar Catalog's CSV.
func ParseMcGill(R io.Reader) ([]data.Magnetar, error) {
	Rows, err := ReadCSV(R)
	if err != nil {
		return nil, err
	}
	for _, Must := range []string{"Name", "Period", "Pdot", "RA", "Decl"} {
		if _, ok := Rows[0][Must]; !ok {
			return nil, fmt.Errorf("the McGill catalog has changed: no %q column", Must)
		}
	}
	var Magnetars []data.Magnetar
	for _, Row := range Rows {
		if Row["Name"] == "" {
			continue
		}
		M := data.Magnetar{
			NAME:     data.SomeString(strings.TrimRight(Row["Name"], " #*")), // Drop footnote marks.
			P0:       float(Row["Period"]),
			P0_ERR:   float(Row["Period_Err"]),
			P1:       float(Row["Pdot"]),
			P1_ERR:   float(Row["Pdot_Err"]),
			BSURF:    float(Row["B"]),
			EDOT:     float(Row["Edot"]),
			AGE:      float(Row["Age"]),
			DIST:     float(Row["Dist"]),
			DIST_ERR: float(Row["Dist_EUp"]),
			FLUX:     float(Row["Flux"]),
			LUMIN:    float(Row["Lumin"]),
			ASSOC:    data.SomeString(Row["Assoc"]),
			OPTIR:    data.SomeString(Row["OptIR"]),
			BANDS:    data.SomeString(Row["Bands"]),
			ACTIVITY: data.SomeString(Row["Activity"]),
			REF:      data.SomeString(Row["Ref_Time"]),
		}
		// McGill writes "01 46 22.407"; everyone else writes "01:46:22.407".
		RA := strings.Join(strings.Fields(Row["RA"]), ":")
		Dec := strings.Join(strings.Fields(Row["Decl"]), ":")
		if Pos, err := data.PositionFromSexagesimal(RA, Dec); err == nil {
			M.Position = Pos
		}
		M.ID = int64(len(Magnetars) + 1)
		Magnetars = append(Magnetars, M)
	}
	if len(Magnetars) == 0 {
		return nil, fmt.Errorf("found no magnetars in the McGill catalog")
	}
	return Magnetars, nil
}
