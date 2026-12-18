package app

import (
	"errors"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"

	lip "charm.land/lipgloss/v2"
)

// A pelt: the four colours a coat comes in, for one kind of terminal background.
type Pelt struct {
	Ink    color.Color // Text on the status bar, which is painted in Text.
	Accent color.Color // The title, the active tab and the selected row.
	Text   color.Color // Everything you read.
	Muted  color.Color // Inactive tabs, empty tabs and quiet borders.
}

// A coat: a theme, with one pelt for dark terminals and one for light ones.
type Coat struct {
	Name  string
	Dark  Pelt
	Light Pelt
}

func pelt(Ink, Accent, Text, Muted string) Pelt {
	return Pelt{lip.Color(Ink), lip.Color(Accent), lip.Color(Text), lip.Color(Muted)}
}

// The coats the cat comes with. The first is the one it wears by default.
var Coats = []Coat{
	{
		Name:  "koshka",
		Dark:  pelt("#000000", "#DF2E2E", "#FFF7AE", "#3C3C3C"),
		Light: pelt("#FFF7AE", "#F5A3A3", "#4A1010", "#D9D2C0"),
	},
	{
		Name:  "tabby",
		Dark:  pelt("#1C1208", "#C8641E", "#F5DEB3", "#5A4632"),
		Light: pelt("#FFF3E0", "#F4B27A", "#4A2C12", "#E2CDB4"),
	},
	{
		Name:  "tuxedo",
		Dark:  pelt("#000000", "#6C6C6C", "#EEEEEE", "#3A3A3A"),
		Light: pelt("#FFFFFF", "#BDBDBD", "#111111", "#E0E0E0"),
	},
	{
		Name:  "siamese",
		Dark:  pelt("#2B1D14", "#3A6EA5", "#F3E9DC", "#6B4F3A"),
		Light: pelt("#FBF5EC", "#A9C7E8", "#3B2A1E", "#DCCDBB"),
	},
	{
		Name:  "russian-blue",
		Dark:  pelt("#0E1A24", "#2E8B57", "#D7E3EC", "#4A5D6E"),
		Light: pelt("#F2F6F9", "#9FD8B5", "#1F2F3D", "#CBD6DF"),
	},
}

// The coat asked for with --coat, if any.
var CoatName string

// Every coat the cat owns, and which one it is wearing.
type Closet struct {
	Coats []Coat
	Worn  int    // Which coat is on.
	Light string // auto, dark or light: which pelt to show.
	Path  string // Where the config file lives (or would).
}

// The coat being worn.
func (W Closet) Coat() Coat { return W.Coats[W.Worn] }

// The pelt to show, on a dark terminal or a light one.
func (W Closet) Pelt(Dark bool) Pelt {
	switch W.Light {
	case "dark":
		Dark = true
	case "light":
		Dark = false
	}
	if Dark {
		return W.Coat().Dark
	}
	return W.Coat().Light
}

// The styles to use outside the TUI, guessing the terminal's background if asked to.
func (W Closet) Outdoors() Sass {
	Dark := true
	if W.Light == "auto" || W.Light == "" {
		Dark = lip.HasDarkBackground(os.Stdin, os.Stdout)
	}
	return Groom(W.Pelt(Dark))
}

// The coat names, in order.
func (W Closet) Names() []string {
	Names := make([]string, len(W.Coats))
	for i, C := range W.Coats {
		Names[i] = C.Name
	}
	return Names
}

// What the config file looks like.
type Burrow struct {
	Coat  string                `toml:"coat"`
	Light string                `toml:"light"`
	Coats map[string]CoatRecipe `toml:"coats"`
}

type CoatRecipe struct {
	Dark  *PeltRecipe `toml:"dark"`
	Light *PeltRecipe `toml:"light"`
}

type PeltRecipe struct {
	Ink    string `toml:"ink"`
	Accent string `toml:"accent"`
	Text   string `toml:"text"`
	Muted  string `toml:"muted"`
}

// A colour: #RGB, #RRGGBB, or an ANSI colour from 0 to 255.
var Dye = regexp.MustCompile(`^(#[0-9a-fA-F]{3}|#[0-9a-fA-F]{6}|25[0-5]|2[0-4][0-9]|1?[0-9]{1,2})$`)

func (R PeltRecipe) Pelt() (Pelt, error) {
	for _, F := range []struct{ Name, Value string }{
		{"ink", R.Ink}, {"accent", R.Accent}, {"text", R.Text}, {"muted", R.Muted},
	} {
		if F.Value == "" {
			return Pelt{}, fmt.Errorf("%s is missing", F.Name)
		}
		if !Dye.MatchString(F.Value) {
			return Pelt{}, fmt.Errorf("%s %q is not a colour (use #RRGGBB, #RGB or 0-255)", F.Name, F.Value)
		}
	}
	return pelt(R.Ink, R.Accent, R.Text, R.Muted), nil
}

func (R CoatRecipe) Coat(Name string) (Coat, error) {
	if R.Dark == nil && R.Light == nil {
		return Coat{}, fmt.Errorf("coat %q needs a dark or a light pelt", Name)
	}
	if R.Dark == nil {
		R.Dark = R.Light
	}
	if R.Light == nil {
		R.Light = R.Dark
	}
	Dark, err := R.Dark.Pelt()
	if err != nil {
		return Coat{}, fmt.Errorf("coat %q, dark pelt: %w", Name, err)
	}
	Light, err := R.Light.Pelt()
	if err != nil {
		return Coat{}, fmt.Errorf("coat %q, light pelt: %w", Name, err)
	}
	return Coat{Name: Name, Dark: Dark, Light: Light}, nil
}

// Where the config file lives.
func BurrowPath() (string, error) {
	Dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(Dir, "koshka", "koshka.toml"), nil
}

// Open the closet: read the config file, if there is one, and pick a coat.
// The coat named by Flag wins, then KOSHKA_COAT, then the file's, then the first built-in one.
func Wardrobe(Flag string) (Closet, error) {
	W := Closet{Coats: slices.Clone(Coats), Light: "auto"}

	Path, err := BurrowPath()
	if err != nil {
		return W, err
	}
	W.Path = Path

	var B Burrow
	Meta, err := toml.DecodeFile(Path, &B)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return W, fmt.Errorf("couldn't read %s: %w", Path, err)
	default:
		if Odd := Meta.Undecoded(); len(Odd) > 0 {
			Keys := make([]string, len(Odd))
			for i, K := range Odd {
				Keys[i] = K.String()
			}
			return W, fmt.Errorf("%s: the cat doesn't know %s", Path, strings.Join(Keys, ", "))
		}
	}

	switch B.Light {
	case "":
	case "auto", "dark", "light":
		W.Light = B.Light
	default:
		return W, fmt.Errorf("%s: light must be auto, dark or light, not %q", Path, B.Light)
	}

	Names := make([]string, 0, len(B.Coats))
	for Name := range B.Coats {
		Names = append(Names, Name)
	}
	sort.Strings(Names)
	for _, Name := range Names {
		C, err := B.Coats[Name].Coat(Name)
		if err != nil {
			return W, fmt.Errorf("%s: %w", Path, err)
		}
		if i := W.Find(Name); i >= 0 {
			W.Coats[i] = C
		} else {
			W.Coats = append(W.Coats, C)
		}
	}

	Want := Flag
	if Want == "" {
		Want = os.Getenv("KOSHKA_COAT")
	}
	if Want == "" {
		Want = B.Coat
	}
	if Want != "" {
		if W.Worn = W.Find(Want); W.Worn < 0 {
			W.Worn = 0
			return W, fmt.Errorf("the cat has no %q coat; try one of: %s", Want, strings.Join(W.Names(), ", "))
		}
	}
	return W, nil
}

// Which coat has this name, or -1.
func (W Closet) Find(Name string) int {
	return slices.IndexFunc(W.Coats, func(C Coat) bool { return strings.EqualFold(C.Name, Name) })
}

// Four little squares, one per colour of the pelt.
func Swatch(P Pelt) string {
	var B strings.Builder
	for _, C := range []color.Color{P.Ink, P.Accent, P.Text, P.Muted} {
		B.WriteString(lip.NewStyle().Background(C).Render("  "))
	}
	return B.String()
}
