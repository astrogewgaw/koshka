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
	// Every object has a page of its own, with everything known about it.
	Objects := map[string][]byte{}
	for _, Page := range Pages {
		for _, Href := range ObjectLinks(Page.Body) {
			if _, ok := Objects[Href]; ok {
				continue
			}
			Body, err := PounceURL(ctx, T, Base.ResolveReference(&url.URL{Path: Href}).String())
			if err != nil {
				return nil, err
			}
			Objects[Href] = Body
		}
	}
	LPTs, err := ParseLPTCatalogue(Pages, Objects, bytes.NewReader(Refs), Base)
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

var objectHref = regexp.MustCompile(`^/published/ulp/\d+$`)

// The links to every object's own page, e.g. "/published/ulp/14".
func ObjectLinks(Page []byte) []string {
	Doc, err := html.Parse(bytes.NewReader(Page))
	if err != nil {
		return nil
	}
	var Links []string
	for N := range Doc.Descendants() {
		if N.Type == html.ElementNode && N.Data == "a" {
			if Href := attr(N, "href"); objectHref.MatchString(Href) && !slices.Contains(Links, Href) {
				Links = append(Links, Href)
			}
		}
	}
	return Links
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
	power     = regexp.MustCompile(`^(` + numRe + `)\^(` + numRe + `)$`)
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

// Read a value as the LPT catalogue writes it: "117 ± 1", "(3.9 ± 0.5) × 10^-13", "10^33",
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
	case power.MatchString(S):
		G := power.FindStringSubmatch(S)
		Base, _ := strconv.ParseFloat(G[1], 64)
		Exp, _ := strconv.ParseFloat(G[2], 64)
		M.VALUE = data.Some(math.Pow(Base, Exp))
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

var headerGroup = regexp.MustCompile(`\s*\(([^()]*)\)`)

// Split a parameter's header into its name, unit and component:
// "Dispersion measure (pc cm⁻³)" → "Dispersion measure", "pc cm⁻³", "";
// "Mass (M☉) (primary)" → "Mass", "M☉", "primary";
// "Orbit: semi-major axis (projected) (lsec)" → "Orbit: semi-major axis (projected)", "lsec", "".
// The unit is the last group that is not a component.
func SplitParameter(H string) (Name, Unit, Component string) {
	H = strings.Join(strings.Fields(H), " ")
	Groups := headerGroup.FindAllStringSubmatchIndex(H, -1)
	Drop := map[int]bool{}
	for i := len(Groups) - 1; i >= 0; i-- {
		G := H[Groups[i][2]:Groups[i][3]]
		switch {
		case G == "primary" || G == "secondary":
			if Component == "" {
				Component, Drop[i] = G, true
			}
		case Unit == "":
			Unit, Drop[i] = G, true
		}
		if Unit != "" {
			break
		}
	}
	var B strings.Builder
	Last := 0
	for i, G := range Groups {
		if Drop[i] {
			B.WriteString(H[Last:G[0]])
			Last = G[1]
		}
	}
	B.WriteString(H[Last:])
	return strings.TrimSpace(B.String()), Unit, Component
}

// Every value of one summary parameter, and which of them the summary uses.
type summaryText struct {
	All  []string
	Best int
}

// Everything Кошка learns about one LPT, while it reads the catalogue.
type lptNotes struct {
	LPT  *data.LPT
	Seen map[string]int // Which measurement a parameter, component, value and reference went to.
}

// Note down a measurement, or, if the same value from the same reference was
// already noted from another table or page, just note where else it appears.
func (N *lptNotes) note(M data.LPTMeasurement, Source string) {
	Clean, _ := cleanPosition(M.PARAMETER.String, M.TEXT.String)
	Key := strings.Join([]string{M.PARAMETER.String, M.COMPONENT.String, Clean, M.REF.String}, "\x00")
	if i, ok := N.Seen[Key]; ok {
		Old := &N.LPT.MEASUREMENTS[i]
		if !slices.Contains(strings.Split(Old.SOURCES.String, "; "), Source) {
			Old.SOURCES.String += "; " + Source
		}
		if !Old.CONFIDENCE.Valid {
			Old.CONFIDENCE = M.CONFIDENCE
		}
		if !Old.FREQ_BAND.Valid {
			Old.FREQ_BAND = M.FREQ_BAND
		}
		if !Old.DOI.Valid {
			Old.DOI, Old.TITLE = M.DOI, M.TITLE
		}
		if !Old.ERR_UNIT.Valid {
			Old.ERR_UNIT = M.ERR_UNIT
		}
		return
	}
	M.SOURCES = data.SomeString(Source)
	N.Seen[Key] = len(N.LPT.MEASUREMENTS)
	N.LPT.MEASUREMENTS = append(N.LPT.MEASUREMENTS, M)
}

// Object pages write positions with their units: "14:24:31.40 ± 0.03 s" and
// "-61:26:10.8 ± 0.2″". Take the units off, to read the value, and keep the
// error's unit.
func cleanPosition(Parameter, Text string) (Clean, ErrUnit string) {
	Clean = Text
	switch strings.ToLower(Parameter) {
	case "right ascension", "declination":
	default:
		return Clean, ""
	}
	for _, U := range []string{"″", "\"", " s", "s"} {
		if strings.HasSuffix(Clean, U) {
			Clean = strings.TrimSpace(strings.TrimSuffix(Clean, U))
			if strings.Contains(Clean, "±") {
				ErrUnit = strings.TrimSpace(U)
			}
			break
		}
	}
	return Clean, ErrUnit
}

// Describe a value: what it is, where it came from, and who reported it.
func describe(Text, Parameter, Unit, Component string, Cites []LPTRef) data.LPTMeasurement {
	M := data.LPTMeasurement{TEXT: data.SomeString(Text)}
	if !strings.EqualFold(Parameter, "Progenitor") && !strings.HasPrefix(Parameter, "Spectral type") {
		Clean, ErrUnit := cleanPosition(Parameter, Text)
		M = ParseLPTValue(Clean)
		M.TEXT, M.ERR_UNIT = data.SomeString(Text), data.SomeString(ErrUnit)
	}
	M.PARAMETER, M.UNIT, M.COMPONENT = data.SomeString(Parameter), data.SomeString(Unit), data.SomeString(Component)
	if strings.EqualFold(Parameter, "Right ascension") && M.VALUE.Valid && strings.Contains(Text, ":") {
		M.VALUE.Float64 *= 15 // Written in hours, kept in degrees, like the column says.
	}
	var Names, Titles, DOIs []string
	for _, C := range Cites {
		Names, Titles, DOIs = append(Names, C.Citation), append(Titles, C.Title), append(DOIs, C.DOI)
	}
	M.REF = data.SomeString(strings.Join(Names, "; "))
	M.TITLE = data.SomeString(strings.Join(Titles, "; "))
	M.DOI = data.SomeString(strings.Join(DOIs, "; "))
	return M
}

// Combine every table of the LPT catalogue, and every object's own page, into one list of LPTs.
// Objects maps the path of each object's page (e.g. "/published/ulp/14") to the page;
// objects without a page get only what the tables say.
func ParseLPTCatalogue(Pages []LPTPage, Objects map[string][]byte, Refs io.Reader, Base *url.URL) ([]data.LPT, error) {
	References, err := ParseLPTRefs(Refs)
	if err != nil {
		return nil, err
	}
	ByCitation := map[string]LPTRef{}
	for _, R := range References {
		ByCitation[R.Citation] = R
	}

	var (
		Notes  []*lptNotes
		ByName = map[string]*lptNotes{}
		Paths  = map[*lptNotes]string{}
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
			N, ok := ByName[Name]
			if !ok {
				L := &data.LPT{NAME: data.SomeString(Name)}
				if ASCII := strings.ReplaceAll(Name, "−", "-"); ASCII != Name {
					L.ALIASES = data.SomeString(ASCII)
				}
				if Link != "" {
					L.URL = data.SomeString(Base.ResolveReference(&url.URL{Path: Link}).String())
				}
				N = &lptNotes{LPT: L, Seen: map[string]int{}}
				ByName[Name] = N
				Notes = append(Notes, N)
				if Link != "" {
					Paths[N] = Link
				}
			}
			for c := 1; c < len(Row) && c < len(Header); c++ {
				Parameter, Unit, Component := SplitParameter(Header[c])
				for _, E := range cellEntries(Row[c]) {
					var Cites []LPTRef
					for _, R := range E.Refs {
						if Ref, ok := References[R]; ok {
							Cites = append(Cites, Ref)
						}
					}
					N.note(describe(E.Text, Parameter, Unit, Component, Cites), Page.Name)
				}
			}
		}
	}
	if len(Notes) == 0 {
		return nil, fmt.Errorf("found no LPTs in the LPT catalogue")
	}

	// Each object's own page: Parameter, Value, Confidence, Frequency band, Reference.
	for _, N := range Notes {
		Page, ok := Objects[Paths[N]]
		if !ok {
			continue
		}
		Header, Rows, err := readCells(Page)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", N.LPT.NAME.String, err)
		}
		if len(Header) < 5 || !strings.EqualFold(Header[0], "Parameter") || !strings.EqualFold(Header[1], "Value") {
			return nil, fmt.Errorf("the LPT catalogue has changed: %s's page starts with %q", N.LPT.NAME.String, Header)
		}
		for _, Row := range Rows {
			if len(Row) < 5 {
				continue
			}
			Head, _ := textOf(Row[0])
			Parameter, Unit, Component := SplitParameter(Head)
			Confidence, _ := textOf(Row[2])
			Band, _ := textOf(Row[3])
			Citation, Link := textOf(Row[4])
			// References link to the reference list, or straight to a DOI.
			var Cites []LPTRef
			if i := strings.Index(Link, "#ref_"); i >= 0 {
				if Ref, ok := References[Link[i+1:]]; ok {
					Cites = []LPTRef{Ref}
				}
			}
			if Cites == nil && Citation != "" {
				Ref := ByCitation[Citation]
				Ref.Citation = Citation
				if i := strings.Index(Link, "doi.org/"); i >= 0 {
					Ref.DOI = Link[i+len("doi.org/"):]
				}
				Cites = []LPTRef{Ref}
			}
			for _, E := range cellEntries(Row[1]) {
				Text := E.Text
				if Unit != "" {
					Text = strings.TrimSpace(strings.TrimSuffix(Text, Unit)) // "0.116 ± 0.016 kpc" → "0.116 ± 0.016".
				}
				M := describe(Text, Parameter, Unit, Component, Cites)
				M.CONFIDENCE, M.FREQ_BAND = data.SomeString(Confidence), data.SomeString(Band)
				N.note(M, "Object page")
			}
		}
	}

	LPTs := make([]data.LPT, len(Notes))
	for i, N := range Notes {
		L := N.LPT
		L.ID = int64(i + 1)
		var RA, Dec *data.LPTMeasurement
		var Cites []string
		Texts := map[*data.NullString]*summaryText{}
		for j := range L.MEASUREMENTS {
			M := &L.MEASUREMENTS[j]
			for _, C := range strings.Split(M.REF.String, "; ") {
				if C != "" && !slices.Contains(Cites, C) {
					Cites = append(Cites, C)
				}
			}
			if M.COMPONENT.Valid {
				continue // The summary describes the system, not its parts.
			}
			switch strings.ToLower(M.PARAMETER.String) {
			case "progenitor":
				if !L.PROGENITOR.Valid {
					L.PROGENITOR = M.TEXT
				}
			case "right ascension":
				if Precise(*M) && (RA == nil || MorePrecise(*M, RA.VALUE, RA.ERR)) {
					RA = M
				}
			case "declination":
				if Precise(*M) && (Dec == nil || MorePrecise(*M, Dec.VALUE, Dec.ERR)) {
					Dec = M
				}
			}
			if V, Err, Text := summaryFields(L, M.PARAMETER.String); V != nil {
				T, ok := Texts[Text]
				if !ok {
					T = &summaryText{}
					Texts[Text] = T
				}
				T.All = append(T.All, M.TEXT.String)
				if Precise(*M) && (!V.Valid || MorePrecise(*M, *V, *Err)) {
					*V, *Err = M.VALUE, M.ERR
					T.Best = len(T.All) - 1
				}
			}
		}
		// Every value, as the catalogue writes it, with the one the summary uses first.
		for Text, T := range Texts {
			Ordered := append([]string{T.All[T.Best]}, slices.Delete(slices.Clone(T.All), T.Best, T.Best+1)...)
			*Text = data.SomeString(strings.Join(Ordered, "; "))
		}
		// Positions come only from the catalogue: an object it gives no position for has none.
		if RA != nil && Dec != nil {
			RAText, _ := cleanPosition(RA.PARAMETER.String, RA.TEXT.String)
			DecText, _ := cleanPosition(Dec.PARAMETER.String, Dec.TEXT.String)
			RAText, _, _ = strings.Cut(RAText, " ±")
			DecText, _, _ = strings.Cut(DecText, " ±")
			if Pos, err := data.PositionFromSexagesimal(RAText, strings.ReplaceAll(DecText, "−", "-")); err == nil {
				L.Position = Pos
				L.RAJ_ERR, L.DECJ_ERR = RA.ERR, Dec.ERR
			}
		}
		L.REFS = data.SomeString(strings.Join(Cites, "; "))
		LPTs[i] = *L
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
