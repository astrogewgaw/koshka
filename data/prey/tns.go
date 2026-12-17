package prey

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/astrogewgaw/koshka/data"
)

const TNSURL = "https://www.wis-tns.org/system/files/tns_public_objects/tns_public_objects.csv.zip"

func HuntTNS(ctx context.Context, T Tracks) (*Catch, error) {
	if !T.TNS.Ok() {
		return nil, fmt.Errorf("the TNS needs a bot ID, bot name and API key (set KOSHKA_TNS_BOT_ID, KOSHKA_TNS_BOT_NAME and KOSHKA_TNS_API_KEY)")
	}
	Form := url.Values{"api_key": {T.TNS.APIKey}}
	Req, err := http.NewRequest(http.MethodPost, TNSURL, strings.NewReader(Form.Encode()))
	if err != nil {
		return nil, err
	}
	Req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	Req.Header.Set("User-Agent", TNSMarker(T.TNS))
	Zip, err := Pounce(ctx, T, Req)
	if err != nil {
		return nil, err
	}
	CSV, err := Unzip(Zip)
	if err != nil {
		return nil, err
	}
	FRBs, Version, err := ParseTNS(bytes.NewReader(CSV))
	if err != nil {
		return nil, err
	}
	return &Catch{
		Catalog: "frbs",
		Model:   &data.FRB{},
		Rows:    FRBs,
		Count:   len(FRBs),
		Source:  TNSURL,
		Version: Version,
	}, nil
}

// The TNS wants bots to introduce themselves in the User-Agent.
func TNSMarker(T TNS) string {
	return fmt.Sprintf(`tns_marker{"tns_id": %s, "type": "bot", "name": %s}`,
		strconv.Quote(T.BotID), strconv.Quote(T.BotName))
}

// Pull the first file out of a zip archive.
func Unzip(Zip []byte) ([]byte, error) {
	Archive, err := zip.NewReader(bytes.NewReader(Zip), int64(len(Zip)))
	if err != nil {
		return nil, err
	}
	for _, F := range Archive.File {
		if F.FileInfo().IsDir() {
			continue
		}
		R, err := F.Open()
		if err != nil {
			return nil, err
		}
		defer R.Close()
		return io.ReadAll(R)
	}
	return nil, fmt.Errorf("the zip archive is empty")
}

// Parse the TNS public objects CSV, keeping only the FRBs. The file may start with a
// timestamp line before the header, and columns are found by name, not position.
func ParseTNS(R io.Reader) ([]data.FRB, string, error) {
	Reader := csv.NewReader(R)
	Reader.FieldsPerRecord = -1
	Reader.LazyQuotes = true

	var (
		Header  map[string]int
		Version string
		FRBs    []data.FRB
	)
	for {
		Rec, err := Reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, "", err
		}
		if Header == nil {
			Lower := make(map[string]int, len(Rec))
			for i, H := range Rec {
				Lower[strings.ToLower(strings.TrimSpace(H))] = i
			}
			_, HasName := Lower["name"]
			_, HasRA := Lower["ra"]
			if HasName && HasRA {
				Header = Lower
			} else if len(Rec) > 0 && Version == "" {
				Version = strings.TrimSpace(strings.Join(Rec, " "))
			}
			continue
		}

		Get := func(Keys ...string) string {
			for _, K := range Keys {
				if i, ok := Header[K]; ok && i < len(Rec) {
					return strings.TrimSpace(Rec[i])
				}
			}
			return ""
		}
		Prefix, Type := Get("name_prefix"), Get("type")
		if !strings.EqualFold(Prefix, "FRB") && !strings.EqualFold(Type, "FRB") {
			continue
		}
		F := data.FRB{
			NAME:            data.SomeString(strings.TrimSpace(Prefix + " " + Get("name"))),
			INTERNAL_NAMES:  data.SomeString(Get("internal_names")),
			DISCOVERY_DATE:  data.SomeString(Get("discoverydate", "discovery_date")),
			REPORTING_GROUP: data.SomeString(Get("reporting_group")),
			SOURCE_GROUP:    data.SomeString(Get("source_group")),
			REDSHIFT:        float(Get("redshift")),
			DM:              float(Get("dm")),
			DM_ERR:          float(Get("dm_err", "dmerr")),
			REPEATER:        data.SomeString(Get("repeater_of", "repeater", "repeater_of_objid")),
		}
		RA, Dec := float(Get("ra", "radeg")), float(Get("declination", "dec", "decdeg"))
		if RA.Valid && Dec.Valid {
			F.Position = data.PositionFromDegrees(RA.Float64, Dec.Float64)
		} else if Pos, err := data.PositionFromSexagesimal(Get("ra"), Get("declination", "dec")); err == nil {
			F.Position = Pos
		}
		F.ID = int64(len(FRBs) + 1)
		FRBs = append(FRBs, F)
	}
	if Header == nil {
		return nil, "", fmt.Errorf("the TNS file has no header with name and ra columns")
	}
	if len(FRBs) == 0 {
		return nil, "", fmt.Errorf("found no FRBs in the TNS file")
	}
	if Version == "" {
		Version = time.Now().UTC().Format(time.DateOnly)
	}
	return FRBs, Version, nil
}
