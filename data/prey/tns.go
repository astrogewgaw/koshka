package prey

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/astrogewgaw/koshka/data"
)

// The TNS stages a daily list of every public FRB, with its FRB-specific properties.
const TNSURL = "https://www.wis-tns.org/sites/default/files/tns_public_objects/tns_public_frbs.csv.zip"

func HuntTNS(ctx context.Context, T Tracks) (*Catch, error) {
	if !T.TNS.Ok() {
		return nil, fmt.Errorf("the TNS wants to know who is asking: give your full name with --tns-name or KOSHKA_TNS_NAME")
	}
	Req, err := http.NewRequest(http.MethodGet, TNSURL, nil)
	if err != nil {
		return nil, err
	}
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

// The TNS wants every download to say who it is for, in the User-Agent:
// tns_marker{"tns_id":0,"type":"guest","name":"Full Name"}.
func TNSMarker(T TNS) string {
	T = T.Settled()
	Type, _ := json.Marshal(T.Type)
	Name, _ := json.Marshal(strings.TrimSpace(T.Name))
	return fmt.Sprintf(`tns_marker{"tns_id":%d,"type":%s,"name":%s}`, T.ID, Type, Name)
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

// Write "FRB20180916B" (or "20180916B") the way people do: "FRB 20180916B".
func FRBName(S string) string {
	S = strings.TrimSpace(S)
	if S == "" {
		return ""
	}
	return "FRB " + strings.TrimSpace(strings.TrimPrefix(S, "FRB"))
}

// Parse the TNS list of public FRBs. Its first line is the time the list was made,
// its second the column headers. Bursts seen more than once appear once per
// observation; Кошка keeps the first.
func ParseTNS(R io.Reader) ([]data.FRB, string, error) {
	Reader := csv.NewReader(R)
	Reader.FieldsPerRecord = -1
	Reader.LazyQuotes = true

	Stamp, err := Reader.Read()
	if err != nil {
		return nil, "", fmt.Errorf("the TNS file is empty: %w", err)
	}
	Version := strings.TrimSpace(strings.Join(Stamp, " "))
	Head, err := Reader.Read()
	if err != nil {
		return nil, "", fmt.Errorf("the TNS file has no header: %w", err)
	}
	Header := map[string]int{}
	for i, H := range Head {
		Header[strings.ToLower(strings.TrimSpace(H))] = i
	}
	for _, Must := range []string{"objid", "name", "ra", "dec", "dm"} {
		if _, ok := Header[Must]; !ok {
			return nil, "", fmt.Errorf("the TNS file has changed: no %q column", Must)
		}
	}

	var (
		FRBs []data.FRB
		Seen = map[string]bool{}
	)
	for {
		Rec, err := Reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, "", err
		}
		Get := func(Key string) string {
			if i, ok := Header[Key]; ok && i < len(Rec) {
				return strings.TrimSpace(Rec[i])
			}
			return ""
		}
		Num := func(Key string) data.NullFloat { return float(Get(Key)) }
		Str := func(Key string) data.NullString {
			V := Get(Key)
			if strings.EqualFold(V, "None") {
				V = ""
			}
			return data.SomeString(V)
		}

		ID := Get("objid")
		if ID == "" || Seen[ID] {
			continue
		}
		Seen[ID] = true
		ObjID := Num("objid")

		F := data.FRB{
			OBJID:                 int64(ObjID.Float64),
			NAME:                  data.SomeString(FRBName(Get("name"))),
			TNS_NAME:              Str("name"),
			REPEATER:              data.SomeString(FRBName(Get("repeater_of"))),
			RA_ERR:                Num("ra_err"),
			DEC_ERR:               Num("dec_err"),
			DISCOVERY_DATE:        Str("discovery_date"),
			DISCOVERY_JD:          Num("discovery_jd"),
			REPORTING_GROUP:       Str("reporting_group"),
			DATA_SOURCE_GROUP:     Str("data_source_group"),
			INSTRUMENT:            Str("instrument"),
			REDSHIFT:              Num("redshift"),
			HOST_REDSHIFT:         Num("host_redshift"),
			DM:                    Num("dm"),
			DM_ERR:                Num("dm_err"),
			GALACTIC_MAX_DM:       Num("galactic_max_dm"),
			GALACTIC_MAX_DM_MODEL: Str("galactic_max_dm_model"),
			SNR:                   Num("snr"),
			FLUX:                  Num("flux"),
			FLUX_ERR:              Num("fluxerr"),
			FLUX_UNITS:            Str("flux_units"),
			FLUENCE:               Num("fluence"),
			FLUENCE_ERR:           Num("fluence_err"),
			FLUENCE_UNITS:         Str("fluence_units"),
			BURST_WIDTH:           Num("burst_width"),
			BURST_WIDTH_ERR:       Num("burst_width_err"),
			BURST_WIDTH_UNITS:     Str("burst_width_units"),
			SCATTERING_TIME:       Num("scattering_time"),
			SCATTERING_TIME_ERR:   Num("scattering_time_err"),
			SCATTERING_TIME_UNITS: Str("scattering_time_units"),
			RM:                    Num("rm"),
			RM_ERR:                Num("rm_err"),
			RM_UNITS:              Str("rm_units"),
			FRAC_LIN_POL:          Num("frac_lin_pol"),
			FRAC_LIN_POL_ERR:      Num("frac_lin_pol_err"),
			FRAC_CIRC_POL:         Num("frac_circ_pol"),
			FRAC_CIRC_POL_ERR:     Num("frac_circ_pol_err"),
			REF_FREQ:              Num("ref_freq"),
			REF_FREQ_UNITS:        Str("ref_freq_units"),
			INST_BANDWIDTH:        Num("inst_bandwidth"),
			INST_BANDWIDTH_UNITS:  Str("inst_bandwidth_units"),
			SAMPLING_TIME:         Num("sampling_time"),
			SAMPLING_TIME_UNITS:   Str("sampling_time_units"),
		}
		if RA, Dec := Num("ra"), Num("dec"); RA.Valid && Dec.Valid {
			F.Position = data.PositionFromDegrees(RA.Float64, Dec.Float64)
		}
		F.ID = int64(len(FRBs) + 1)
		FRBs = append(FRBs, F)
	}
	if len(FRBs) == 0 {
		return nil, "", fmt.Errorf("found no FRBs in the TNS file")
	}
	return FRBs, Version, nil
}
