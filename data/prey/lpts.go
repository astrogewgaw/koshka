package prey

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"io"

	"github.com/astrogewgaw/koshka/data"
)

// No one keeps an LPT catalogue yet, so Кошка keeps its own.
//
//go:embed lpts.csv
var LPTList []byte

func HuntLPTs(ctx context.Context, T Tracks) (*Catch, error) {
	LPTs, err := ParseLPTs(bytes.NewReader(LPTList))
	if err != nil {
		return nil, err
	}
	return &Catch{
		Catalog: "lpts",
		Model:   &data.LPT{},
		Rows:    LPTs,
		Count:   len(LPTs),
		Source:  "koshka/data/prey/lpts.csv",
		Version: "curated",
	}, nil
}

func ParseLPTs(R io.Reader) ([]data.LPT, error) {
	Rows, err := ReadCSV(R)
	if err != nil {
		return nil, err
	}
	var LPTs []data.LPT
	for _, Row := range Rows {
		L := data.LPT{
			NAME:    data.SomeString(Row["name"]),
			ALIASES: data.SomeString(Row["aliases"]),
			P0:      float(Row["period_s"]),
			DM:      float(Row["dm"]),
			YEAR:    float(Row["year"]),
			REF:     data.SomeString(Row["ref"]),
		}
		if !L.NAME.Valid {
			continue
		}
		Pos, err := data.PositionFromSexagesimal(Row["ra"], Row["dec"])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", Row["name"], err)
		}
		// Keep the coordinates exactly as precise as they were written.
		Pos.RAJ, Pos.DECJ = data.SomeString(Row["ra"]), data.SomeString(Row["dec"])
		L.Position = Pos
		L.ID = int64(len(LPTs) + 1)
		LPTs = append(LPTs, L)
	}
	if len(LPTs) == 0 {
		return nil, fmt.Errorf("the LPT list is empty")
	}
	return LPTs, nil
}
