package prey

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/astrogewgaw/koshka/data"
	"golang.org/x/net/html"
)

// The catalogue of long-period radio transients, kept by the MWA image-plane team.
const LPTURL = "https://lpt.mwa-image-plane.cloud.edu.au/published/tables/1"

func HuntLPTs(ctx context.Context, T Tracks) (*Catch, error) {
	Base, _ := url.Parse(LPTURL)
	Main, err := PounceURL(ctx, T, LPTURL)
	if err != nil {
		return nil, err
	}
	// The first table links to every other one, and to the references.
	Pages := []LPTPage{{Name: "", Body: Main}}
	for _, Tab := range TableLinks(Main) {
		if Tab.Href == Base.Path {
			Pages[0].Name = Tab.Name
			continue
		}
		Body, err := PounceURL(ctx, T, Base.ResolveReference(&url.URL{Path: Tab.Href}).String())
		if err != nil {
			return nil, err
		}
		Pages = append(Pages, LPTPage{Name: Tab.Name, Body: Body})
	}
	Refs, err := PounceURL(ctx, T, Base.ResolveReference(&url.URL{Path: "/published/references/"}).String())
	if err != nil {
		return nil, err
	}
	LPTs, err := ParseLPTCatalogue(Pages, bytes.NewReader(Refs), Base)
	if err != nil {
		return nil, err
	}
	return &Catch{
		Catalog: "lpts",
		Model:   &data.LPT{},
		Extras:  []any{&data.LPTMeasurement{}},
		Rows:    LPTs,
		Count:   len(LPTs),
		Source:  LPTURL,
		Version: "web",
	}, nil
}

// One table of the LPT catalogue.
type LPTPage struct {
	Name string
	Body []byte
}

type TabLink struct{ Name, Href string }

// Find the links to every table of the catalogue, e.g. "Main", "Polarisation" and "Position".
func TableLinks(Page []byte) []TabLink {
	Doc, err := html.Parse(bytes.NewReader(Page))
	if err != nil {
		return nil
	}
	var Links []TabLink
	var Walk func(*html.Node)
	Walk = func(N *html.Node) {
		if N.Type == html.ElementNode && (N.Data == "a" || N.Data == "span") && hasClass(N, "nav-link") {
			Href := attr(N, "href")
			Text, _ := textOf(N)
			switch {
			case N.Data == "span" && hasClass(N, "nav-link-active"):
				// The table we are on: its link is the page itself.
				Links = append(Links, TabLink{Text, "/published/tables/1"})
			case regexp.MustCompile(`^/published/tables/\d+$`).MatchString(Href) && Text != "Tables":
				Links = append(Links, TabLink{Text, Href})
			}
		}
		for C := N.FirstChild; C != nil; C = C.NextSibling {
			Walk(C)
		}
	}
	Walk(Doc)
	return Links
}

func attr(N *html.Node, Key string) string {
	for _, A := range N.Attr {
		if A.Key == Key {
			return A.Val
		}
	}
	return ""
}

func hasClass(N *html.Node, Class string) bool {
	return slices.Contains(strings.Fields(attr(N, "class")), Class)
}

// A reference from the catalogue's reference list.
type LPTRef struct{ Citation, Title, DOI string }

// Read the reference list: <li id="ref_1"><b>Author et al. (2022)</b>, <i>Title</i>, doi:...</li>.
func ParseLPTRefs(R io.Reader) (map[string]LPTRef, error) {
	Doc, err := html.Parse(R)
	if err != nil {
		return nil, err
	}
	Refs := map[string]LPTRef{}
	var Walk func(*html.Node)
	Walk = func(N *html.Node) {
		if N.Type == html.ElementNode && N.Data == "li" && strings.HasPrefix(attr(N, "id"), "ref_") {
			var Ref LPTRef
			for C := N.FirstChild; C != nil; C = C.NextSibling {
				if C.Type != html.ElementNode {
					continue
				}
				Text, Link := textOf(C)
				switch C.Data {
				case "b":
					Ref.Citation = Text
				case "i":
					Ref.Title = Text
				case "a":
					Ref.DOI = strings.TrimPrefix(strings.TrimPrefix(Link, "https://doi.org/"), "http://dx.doi.org/")
				}
			}
			Refs[attr(N, "id")] = Ref
			return
		}
		for C := N.FirstChild; C != nil; C = C.NextSibling {
			Walk(C)
		}
	}
	Walk(Doc)
	if len(Refs) == 0 {
		return nil, fmt.Errorf("found no references in the LPT catalogue")
	}
	return Refs, nil
}

// One value in a table cell, with the references it came from.
type entry struct {
	Text string
	Refs []string // "ref_1", ...
}

// Split a cell into its values. Values are separated by <br>; each is followed by
// <sup><a href="...#ref_N">[ref]</a></sup>. Other <sup>s are exponents, and
// <span class="supsub"><sup>+a</sup><sub>-b</sub></span> is an asymmetric error.
func cellEntries(TD *html.Node) []entry {
	var (
		Entries []entry
		Cur     entry
		B       strings.Builder
	)
	Flush := func() {
		Cur.Text = strings.Join(strings.Fields(B.String()), " ")
		if Cur.Text != "" {
			Entries = append(Entries, Cur)
		}
		Cur, B = entry{}, strings.Builder{}
	}
	var Walk func(*html.Node)
	Walk = func(N *html.Node) {
		switch {
		case N.Type == html.TextNode:
			B.WriteString(N.Data)
			return
		case N.Type != html.ElementNode:
		case N.Data == "br":
			Flush()
			return
		case N.Data == "span" && hasClass(N, "supsub"):
			for C := N.FirstChild; C != nil; C = C.NextSibling {
				Text, _ := textOf(C)
				switch C.Data {
				case "sup":
					B.WriteString(" +" + strings.TrimPrefix(Text, "+"))
				case "sub":
					B.WriteString("/" + strings.ReplaceAll(Text, "−", "-"))
				}
			}
			return
		case N.Data == "sup":
			if Link := findLink(N); Link != "" {
				if i := strings.Index(Link, "#"); i >= 0 {
					Cur.Refs = append(Cur.Refs, Link[i+1:])
				}
				return
			}
			Text, _ := textOf(N)
			B.WriteString("^" + Text)
			return
		}
		for C := N.FirstChild; C != nil; C = C.NextSibling {
			Walk(C)
		}
	}
	Walk(TD)
	Flush()
	return Entries
}

func findLink(N *html.Node) string {
	if N.Type == html.ElementNode && N.Data == "a" {
		return attr(N, "href")
	}
	for C := N.FirstChild; C != nil; C = C.NextSibling {
		if L := findLink(C); L != "" {
			return L
		}
	}
	return ""
}

var (
	numRe     = `[+-]?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?`
	sexRe     = `[+-]?\d+:\d+(?::\d+(?:\.\d+)?)?`
	valueRe   = `(` + sexRe + `|` + numRe + `)`
	sciPM     = regexp.MustCompile(`^\(` + valueRe + ` ± (` + numRe + `)\) × 10\^(` + numRe + `)$`)
	sci       = regexp.MustCompile(`^` + valueRe + ` × 10\^(` + numRe + `)$`)
	plusMinus = regexp.MustCompile(`^` + valueRe + ` ± (` + numRe + `)$`)
	asym      = regexp.MustCompile(`^` + valueRe + ` \+(` + numRe + `)/-?(` + numRe + `)$`)
	rangeRe   = regexp.MustCompile(`^` + valueRe + ` - ` + valueRe + `$`)
	plain     = regexp.MustCompile(`^` + valueRe + `$`)
)

// A number, which may be sexagesimal (then in hours or degrees).
func number(S string) (float64, bool) {
	if strings.Contains(S, ":") {
		F, err := data.Sexagesimal(S)
		return F, err == nil
	}
	F, err := strconv.ParseFloat(S, 64)
	return F, err == nil
}

// Read a value as the LPT catalogue writes it: "117 ± 1", "(3.9 ± 0.5) × 10^-13",
// "< 1400", "~ 4.7", "0.40 - 9.10", "4841.94 +0.12/-0.14" or "-61:26:10.8 ± 0.2".
func ParseLPTValue(Text string) data.LPTMeasurement {
	M := data.LPTMeasurement{TEXT: data.SomeString(Text)}
	S := strings.TrimSpace(strings.ReplaceAll(Text, "−", "-"))
	for _, Q := range []string{"≲", "≳", "<", ">", "~"} {
		if strings.HasPrefix(S, Q) {
			M.QUALIFIER = data.SomeString(Q)
			S = strings.TrimSpace(strings.TrimPrefix(S, Q))
			break
		}
	}
	Set := func(V, E string, Scale float64) {
		if F, ok := number(V); ok {
			M.VALUE = data.Some(F * Scale)
		}
		if E != "" {
			if F, ok := number(E); ok {
				M.ERR = data.Some(F * Scale)
			}
		}
	}
	switch {
	case sciPM.MatchString(S):
		G := sciPM.FindStringSubmatch(S)
		Exp, _ := strconv.ParseFloat(G[3], 64)
		Set(G[1], G[2], math.Pow(10, Exp))
	case sci.MatchString(S):
		G := sci.FindStringSubmatch(S)
		Exp, _ := strconv.ParseFloat(G[2], 64)
		Set(G[1], "", math.Pow(10, Exp))
	case asym.MatchString(S):
		G := asym.FindStringSubmatch(S)
		Set(G[1], "", 1)
		Up, _ := strconv.ParseFloat(G[2], 64)
		Down, _ := strconv.ParseFloat(G[3], 64)
		M.ERR_UP, M.ERR_DOWN, M.ERR = data.Some(Up), data.Some(Down), data.Some((Up+Down)/2)
	case plusMinus.MatchString(S):
		G := plusMinus.FindStringSubmatch(S)
		Set(G[1], G[2], 1)
	case rangeRe.MatchString(S):
		G := rangeRe.FindStringSubmatch(S)
		Lo, ok1 := number(G[1])
		Hi, ok2 := number(G[2])
		if ok1 && ok2 {
			M.LOW, M.HIGH = data.Some(Lo), data.Some(Hi)
			M.QUALIFIER = data.SomeString("range")
		}
	case plain.MatchString(S):
		Set(S, "", 1)
	}
	return M
}

// Whether a measurement is a value, rather than a limit or a range.
func Precise(M data.LPTMeasurement) bool {
	switch M.QUALIFIER.String {
	case "", "~":
		return M.VALUE.Valid
	}
	return false
}

// Whether a measurement is more precise than the value we have: a smaller
// relative error wins, and any error beats none.
func MorePrecise(M data.LPTMeasurement, V, Err data.NullFloat) bool {
	Relative := func(V, E data.NullFloat) float64 {
		if !E.Valid || V.Float64 == 0 {
			return math.Inf(1)
		}
		return math.Abs(E.Float64 / V.Float64)
	}
	return Relative(M.VALUE, M.ERR) < Relative(V, Err)
}

// Which summary fields each parameter fills in.
func summaryFields(L *data.LPT, Parameter string) (*data.NullFloat, *data.NullFloat, *data.NullString) {
	switch strings.ToLower(Parameter) {
	case "period":
		return &L.P0, &L.P0_ERR, &L.P0_TEXT
	case "period derivative":
		return &L.P1, &L.P1_ERR, &L.P1_TEXT
	case "dispersion measure":
		return &L.DM, &L.DM_ERR, &L.DM_TEXT
	case "distance":
		return &L.DIST, &L.DIST_ERR, &L.DIST_TEXT
	case "rotation measure":
		return &L.RM, &L.RM_ERR, &L.RM_TEXT
	case "spectral index":
		return &L.SPINDX, &L.SPINDX_ERR, &L.SPINDX_TEXT
	case "fractional circular polarisation":
		return &L.CIRC_POL, &L.CIRC_POL_ERR, &L.CIRC_POL_TEXT
	case "fractional linear polarisation":
		return &L.LIN_POL, &L.LIN_POL_ERR, &L.LIN_POL_TEXT
	case "fractional total polarisation":
		return &L.TOT_POL, &L.TOT_POL_ERR, &L.TOT_POL_TEXT
	}
	return nil, nil, nil
}

// "Dispersion measure (pc cm⁻³)" → "Dispersion measure", "pc cm⁻³".
func splitHeader(H string) (string, string) {
	if i := strings.LastIndex(H, "("); i > 0 && strings.HasSuffix(H, ")") {
		return strings.TrimSpace(H[:i]), strings.TrimSpace(H[i+1 : len(H)-1])
	}
	return strings.TrimSpace(H), ""
}

var jName = regexp.MustCompile(`J(\d{2})(\d{2})(\d{2}(?:\.\d+)?)?([+-])(\d{2})(\d{2})(\d{2}(?:\.\d+)?)?`)

// Work out a rough position from a name like "GPM J1839-10" or "ASKAP J142431.2-612611".
func PositionFromName(Name string) (string, string, bool) {
	G := jName.FindStringSubmatch(strings.ReplaceAll(Name, "−", "-"))
	if G == nil {
		return "", "", false
	}
	RA := G[1] + ":" + G[2]
	if G[3] != "" {
		RA += ":" + G[3]
	}
	Dec := G[4] + G[5] + ":" + G[6]
	if G[7] != "" {
		Dec += ":" + G[7]
	}
	return RA, Dec, true
}

// Combine every table of the LPT catalogue into one list of LPTs.
func ParseLPTCatalogue(Pages []LPTPage, Refs io.Reader, Base *url.URL) ([]data.LPT, error) {
	References, err := ParseLPTRefs(Refs)
	if err != nil {
		return nil, err
	}
	var (
		LPTs   []data.LPT
		ByName = map[string]int{}
		Seen   = map[string]bool{} // Parameter, value and reference: the same value often appears in more than one table.
		RA     = map[string]data.LPTMeasurement{}
		Dec    = map[string]data.LPTMeasurement{}
	)
	for _, Page := range Pages {
		Header, Rows, err := readCells(Page.Body)
		if err != nil {
			return nil, err
		}
		if len(Header) < 2 || !strings.EqualFold(Header[0], "LPT") {
			return nil, fmt.Errorf("the LPT catalogue has changed: the %q table starts with %q", Page.Name, Header)
		}
		for _, Row := range Rows {
			if len(Row) == 0 {
				continue
			}
			Name, Link := textOf(Row[0])
			if Name == "" {
				continue
			}
			i, ok := ByName[Name]
			if !ok {
				L := data.LPT{NAME: data.SomeString(Name)}
				if ASCII := strings.ReplaceAll(Name, "−", "-"); ASCII != Name {
					L.ALIASES = data.SomeString(ASCII)
				}
				if Link != "" {
					L.URL = data.SomeString(Base.ResolveReference(&url.URL{Path: Link}).String())
				}
				i = len(LPTs)
				ByName[Name] = i
				LPTs = append(LPTs, L)
			}
			L := &LPTs[i]
			for c := 1; c < len(Row) && c < len(Header); c++ {
				Parameter, Unit := splitHeader(Header[c])
				for _, E := range cellEntries(Row[c]) {
					if strings.EqualFold(Parameter, "Progenitor") {
						if !L.PROGENITOR.Valid {
							L.PROGENITOR = data.SomeString(E.Text)
						}
						continue
					}
					M := ParseLPTValue(E.Text)
					M.TAB, M.PARAMETER, M.UNIT = data.SomeString(Page.Name), data.SomeString(Parameter), data.SomeString(Unit)
					if strings.EqualFold(Parameter, "Right ascension") && M.VALUE.Valid && strings.Contains(E.Text, ":") {
						M.VALUE.Float64 *= 15 // Written in hours, kept in degrees, like the column says.
					}
					var Cites, Titles, DOIs []string
					for _, R := range E.Refs {
						if Ref, ok := References[R]; ok {
							Cites, Titles, DOIs = append(Cites, Ref.Citation), append(Titles, Ref.Title), append(DOIs, Ref.DOI)
						}
					}
					M.REF = data.SomeString(strings.Join(Cites, "; "))
					M.TITLE = data.SomeString(strings.Join(Titles, "; "))
					M.DOI = data.SomeString(strings.Join(DOIs, "; "))

					Key := Name + "\x00" + Parameter + "\x00" + E.Text + "\x00" + M.REF.String
					if Seen[Key] {
						continue
					}
					Seen[Key] = true
					L.MEASUREMENTS = append(L.MEASUREMENTS, M)

					switch strings.ToLower(Parameter) {
					case "right ascension":
						if _, ok := RA[Name]; !ok {
							RA[Name] = M
						}
					case "declination":
						if _, ok := Dec[Name]; !ok {
							Dec[Name] = M
						}
					}
					if V, Err, Text := summaryFields(L, Parameter); V != nil {
						if Precise(M) && (!V.Valid || MorePrecise(M, *V, *Err)) {
							*V, *Err = M.VALUE, M.ERR
						}
						if Text.Valid {
							Text.String += "; " + E.Text
						} else {
							*Text = data.SomeString(E.Text)
						}
					}
				}
			}
		}
	}
	if len(LPTs) == 0 {
		return nil, fmt.Errorf("found no LPTs in the LPT catalogue")
	}

	for i := range LPTs {
		L := &LPTs[i]
		L.ID = int64(i + 1)
		// Positions: from the Position table, or failing that, from the name.
		R, HasRA := RA[L.NAME.String]
		D, HasDec := Dec[L.NAME.String]
		RAText, DecText := strings.SplitN(R.TEXT.String, " ±", 2)[0], strings.SplitN(D.TEXT.String, " ±", 2)[0]
		if !(HasRA && HasDec) {
			RAText, DecText, HasRA = PositionFromName(L.NAME.String)
			HasDec = HasRA
		}
		if HasRA && HasDec {
			if Pos, err := data.PositionFromSexagesimal(RAText, strings.ReplaceAll(DecText, "−", "-")); err == nil {
				L.Position = Pos
				L.RAJ_ERR, L.DECJ_ERR = R.ERR, D.ERR
			}
		}
		var Cites []string
		for _, M := range L.MEASUREMENTS {
			for _, C := range strings.Split(M.REF.String, "; ") {
				if C != "" && !slices.Contains(Cites, C) {
					Cites = append(Cites, C)
				}
			}
		}
		L.REFS = data.SomeString(strings.Join(Cites, "; "))
	}
	return LPTs, nil
}

// The header texts and the raw cells of the first table on a page.
func readCells(Page []byte) ([]string, [][]*html.Node, error) {
	Doc, err := html.Parse(bytes.NewReader(Page))
	if err != nil {
		return nil, nil, err
	}
	var (
		Header []string
		Rows   [][]*html.Node
		Done   bool
	)
	var Walk func(*html.Node)
	Walk = func(N *html.Node) {
		if Done {
			return
		}
		if N.Type == html.ElementNode && N.Data == "table" {
			for TR := range N.Descendants() {
				if TR.Type != html.ElementNode || TR.Data != "tr" {
					continue
				}
				var Cells []*html.Node
				IsHeader := false
				for C := TR.FirstChild; C != nil; C = C.NextSibling {
					if C.Type == html.ElementNode && (C.Data == "td" || C.Data == "th") {
						IsHeader = IsHeader || C.Data == "th"
						Cells = append(Cells, C)
					}
				}
				if IsHeader && Header == nil {
					for _, C := range Cells {
						Text, _ := textOf(C)
						Header = append(Header, Text)
					}
				} else if !IsHeader && len(Cells) > 0 {
					Rows = append(Rows, Cells)
				}
			}
			Done = true
			return
		}
		for C := N.FirstChild; C != nil; C = C.NextSibling {
			Walk(C)
		}
	}
	Walk(Doc)
	if Header == nil {
		return nil, nil, fmt.Errorf("found no table on the page")
	}
	return Header, Rows, nil
}
