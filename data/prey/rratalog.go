package prey

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/astrogewgaw/koshka/data"
	"golang.org/x/net/html"
)

const RRATalogURL = "https://rratalog.github.io/rratalog/"

func HuntRRATalog(ctx context.Context, T Tracks) (*Catch, error) {
	Page, err := PounceURL(ctx, T, RRATalogURL)
	if err != nil {
		return nil, err
	}
	RRATs, err := ParseRRATalog(bytes.NewReader(Page))
	if err != nil {
		return nil, err
	}
	return &Catch{
		Catalog: "rrats",
		Model:   &data.RRAT{},
		Rows:    RRATs,
		Count:   len(RRATs),
		Source:  RRATalogURL,
		Version: "web",
	}, nil
}

// A table cell's text, and the first link inside it.
type cell struct{ Text, Link string }

func textOf(N *html.Node) (string, string) {
	var B strings.Builder
	var Link string
	var Walk func(*html.Node)
	Walk = func(N *html.Node) {
		switch N.Type {
		case html.TextNode:
			B.WriteString(N.Data)
		case html.ElementNode:
			if N.Data == "a" && Link == "" {
				for _, A := range N.Attr {
					if A.Key == "href" {
						Link = A.Val
					}
				}
			}
		}
		for C := N.FirstChild; C != nil; C = C.NextSibling {
			Walk(C)
		}
	}
	Walk(N)
	return strings.Join(strings.Fields(B.String()), " "), Link
}

// Pull the header and the body rows out of the first table on a page.
func ReadTable(R io.Reader) (Header []string, Rows [][]cell, err error) {
	Doc, err := html.Parse(R)
	if err != nil {
		return nil, nil, err
	}
	var Walk func(*html.Node)
	Walk = func(N *html.Node) {
		if N.Type == html.ElementNode && N.Data == "tr" {
			var Cells []cell
			IsHeader := false
			for C := N.FirstChild; C != nil; C = C.NextSibling {
				if C.Type != html.ElementNode || (C.Data != "td" && C.Data != "th") {
					continue
				}
				IsHeader = IsHeader || C.Data == "th"
				Text, Link := textOf(C)
				Cells = append(Cells, cell{Text, Link})
			}
			if IsHeader && Header == nil {
				for _, C := range Cells {
					Header = append(Header, C.Text)
				}
			} else if !IsHeader && len(Cells) > 0 {
				Rows = append(Rows, Cells)
			}
			return
		}
		for C := N.FirstChild; C != nil; C = C.NextSibling {
			Walk(C)
		}
	}
	Walk(Doc)
	return Header, Rows, nil
}

// Find the column whose header starts with any of the given prefixes.
func column(Header []string, Prefixes ...string) int {
	for i, H := range Header {
		for _, P := range Prefixes {
			if strings.HasPrefix(strings.ToLower(H), strings.ToLower(P)) {
				return i
			}
		}
	}
	return -1
}

// Parse the RRATalog's HTML table. Dotted headers like Ṗ may be written with combining dots. Values look like "3.0253007099(2)"; "--" means missing.
func ParseRRATalog(R io.Reader) ([]data.RRAT, error) {
	Header, Rows, err := ReadTable(R)
	if err != nil {
		return nil, err
	}
	Col := map[string]int{
		"name":  column(Header, "Name"),
		"ra":    column(Header, "RA"),
		"dec":   column(Header, "Dec"),
		"dm":    column(Header, "DM"),
		"p":     column(Header, "Period"),
		"pdot":  column(Header, "Ṗ", "P\u0307"),
		"pep":   column(Header, "Pepoch"),
		"f":     column(Header, "Frequency"),
		"fdot":  column(Header, "Ḟ", "F\u0307"),
		"b":     column(Header, "Bsurf"),
		"edot":  column(Header, "Ė", "E\u0307"),
		"age":   column(Header, "τ"),
		"rate":  column(Header, "Burst Rate"),
		"s1400": column(Header, "S1400"),
		"width": column(Header, "Width"),
	}
	for _, Must := range []string{"name", "ra", "dec", "dm", "p"} {
		if Col[Must] < 0 {
			return nil, fmt.Errorf("the RRATalog has changed: no %q column in %q", Must, Header)
		}
	}

	Get := func(Row []cell, Key string) string {
		if i := Col[Key]; i >= 0 && i < len(Row) {
			return Row[i].Text
		}
		return ""
	}
	// A value with its error, scaled into the units Кошка keeps.
	Num := func(Row []cell, Key string, Scale float64) (data.NullFloat, data.NullFloat) {
		V, E := data.Measure(Get(Row, Key))
		F := data.MaybeFloat(V)
		if F.Valid {
			F.Float64 *= Scale
		}
		if E.Valid {
			E.Float64 *= Scale
		}
		return F, E
	}

	var RRATs []data.RRAT
	for _, Row := range Rows {
		Name := Get(Row, "name")
		if Name == "" {
			continue
		}
		X := data.RRAT{NAME: data.SomeString(Name)}
		if i := Col["name"]; Row[i].Link != "" {
			X.REF = data.SomeString(Row[i].Link)
		}
		RA, RAErr := data.Measure(Get(Row, "ra"))
		Dec, DecErr := data.Measure(Get(Row, "dec"))
		if Pos, err := data.PositionFromSexagesimal(RA, Dec); err == nil {
			X.Position = Pos
			X.RAJ_ERR, X.DECJ_ERR = RAErr, DecErr
		}
		X.DM, X.DM_ERR = Num(Row, "dm", 1)
		X.P0, X.P0_ERR = Num(Row, "p", 1)
		X.P1, X.P1_ERR = Num(Row, "pdot", 1e-15)
		X.PEPOCH, _ = Num(Row, "pep", 1)
		X.F0, X.F0_ERR = Num(Row, "f", 1)
		X.F1, X.F1_ERR = Num(Row, "fdot", 1e-15)
		X.BSURF, _ = Num(Row, "b", 1e12)
		X.EDOT, _ = Num(Row, "edot", 1e31)
		X.AGE, _ = Num(Row, "age", 1e6)
		X.RATE, _ = Num(Row, "rate", 1)
		X.S1400, _ = Num(Row, "s1400", 1)
		X.W50, _ = Num(Row, "width", 1)
		X.ID = int64(len(RRATs) + 1)
		RRATs = append(RRATs, X)
	}
	if len(RRATs) == 0 {
		return nil, fmt.Errorf("found no RRATs in the RRATalog")
	}
	return RRATs, nil
}

// Parse a plain float, treating anything else as missing.
func float(S string) data.NullFloat {
	S = strings.TrimLeft(strings.TrimSpace(S), "~<>")
	if _, err := strconv.ParseFloat(S, 64); err != nil {
		return data.NullFloat{}
	}
	return data.MaybeFloat(S)
}
