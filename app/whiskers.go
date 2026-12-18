package app

import (
	"context"
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"charm.land/fang/v2"
	"github.com/astrogewgaw/koshka/data"
	"github.com/astrogewgaw/koshka/data/prey"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	lip "charm.land/lipgloss/v2"
	ltable "charm.land/lipgloss/v2/table"
)

// The cat's whiskers: how it senses what you want from the command line.
func WhiskerCmd() *cobra.Command {
	var Debug bool

	Root := &cobra.Command{
		Use:   "koshka",
		Short: "Meow-ster of cat-alogs 🐱",
		Long: `Кошка is a terminal user interface for searching through catalogs of radio
transients: pulsars, RRATs, FRBs, magnetars and long-period transients.

Run it with no arguments to browse every cat-alog. The data ships inside the
binary; use "koshka hunt" to fetch fresher copies from upstream.`,
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(Cmd *cobra.Command, _ []string) error {
			W, err := Wardrobe(CoatName)
			if err != nil {
				return err
			}
			return TheCatMeows(Debug || os.Getenv("KOSHKA_DEBUG") != "", W)
		},
	}
	Root.PersistentFlags().StringVar(&data.LitterPath, "db", "", "use this litter box (SQLite database) instead of the usual one")
	Root.PersistentFlags().StringVar(&CoatName, "coat", "", "wear this coat (theme); see \"koshka coats\" (or KOSHKA_COAT)")
	Root.Flags().BoolVar(&Debug, "debug", false, "log to koshka.log (or set KOSHKA_DEBUG)")
	Root.AddCommand(HuntCmd(), NapCmd(), SniffCmd(), CoatsCmd())
	return Root
}

// Run the cat, and its whiskers.
func Whiskers() error {
	// The help is coloured before the flags are read, so only KOSHKA_COAT and the
	// config file can pick its coat. A closet that won't open complains later.
	W, _ := Wardrobe("")
	return fang.Execute(context.Background(), WhiskerCmd(), fang.WithColorSchemeFunc(Fur(W)))
}

// The colours of the cat's fur, for help and errors.
func Fur(W Closet) func(lip.LightDarkFunc) fang.ColorScheme {
	return func(C lip.LightDarkFunc) fang.ColorScheme {
		switch W.Light {
		case "dark", "light":
			C = lip.LightDark(W.Light == "dark")
		}
		Coat := W.Coat()
		S := fang.DefaultColorScheme(C)
		S.Title = C(Coat.Light.Text, Coat.Dark.Accent)
		S.Program = S.Title
		S.Command = C(Coat.Light.Text, Coat.Dark.Text)
		S.ErrorHeader = [2]color.Color{Coat.Dark.Text, Coat.Dark.Accent}
		return S
	}
}

// What to hunt: the named cat-alogs, or all of them.
func ChooseHunters(Names []string, T prey.TNS) ([]prey.Hunter, []string, error) {
	var (
		Chosen   []prey.Hunter
		Warnings []string
	)
	if len(Names) == 0 {
		for _, H := range prey.Hunters {
			if H.Catalog == "frbs" && !T.Ok() {
				Warnings = append(Warnings,
					"Skipping FRBs: the TNS wants to know who is asking. Give your full name with "+
						"--tns-name (or KOSHKA_TNS_NAME). The FRBs you have stay as they are.")
				continue
			}
			Chosen = append(Chosen, H)
		}
		return Chosen, Warnings, nil
	}
	for _, Name := range Names {
		H, err := prey.FindHunter(strings.ToLower(Name))
		if err != nil {
			return nil, nil, err
		}
		if !slices.ContainsFunc(Chosen, func(X prey.Hunter) bool { return X.Catalog == H.Catalog }) {
			Chosen = append(Chosen, H)
		}
	}
	return Chosen, Warnings, nil
}

func HuntCmd() *cobra.Command {
	T := prey.TNSFromEnv()
	Cmd := &cobra.Command{
		Use:   "hunt [cat-alog...]",
		Short: "Fetch fresh cat-alogs from upstream",
		Long: `Fetch fresh copies of the cat-alogs from their upstream sources, and keep them
in your cache, where Кошка will find them from then on.

Cat-alogs: pulsars (ATNF), rrats (RRATalog), frbs (TNS), magnetars (McGill)
and lpts (the LPT catalogue). With no arguments, every cat-alog is hunted.

The TNS asks everyone who downloads its FRBs to say who they are, so FRBs
are only hunted when you give your full name with --tns-name. If you have a
TNS account or bot, give its ID and name with --tns-id and --tns-name (and
--tns-type bot, for a bot).`,
		Example: `# Hunt everything:
koshka hunt

# Hunt just the pulsars and the RRATs:
koshka hunt pulsars rrats

# Hunt FRBs too, as a guest of the TNS:
koshka hunt --tns-name "Your Full Name"

# ...or as a registered TNS user:
KOSHKA_TNS_ID=1234 KOSHKA_TNS_NAME=your_username koshka hunt frbs`,
		ValidArgs: []string{"pulsars", "rrats", "frbs", "magnetars", "lpts"},
		RunE: func(Cmd *cobra.Command, Args []string) error {
			if T.Type != "" && !slices.Contains([]string{"guest", "user", "bot"}, T.Type) {
				return fmt.Errorf("--tns-type must be guest, user or bot, not %q", T.Type)
			}
			Chosen, Warnings, err := ChooseHunters(Args, T)
			if err != nil {
				return err
			}
			for _, W := range Warnings {
				fmt.Fprintln(Cmd.ErrOrStderr(), "🙀", W)
			}
			Base, err := data.ChooseLitter()
			if err != nil {
				return err
			}
			Out := data.LitterPath
			if Out == "" {
				if Out, err = data.FreshLitterPath(); err != nil {
					return err
				}
			}
			W, err := Wardrobe(CoatName)
			if err != nil {
				return err
			}
			return Stalk(Cmd.Context(), Base, Out, Chosen, prey.Tracks{TNS: T}, Cmd.OutOrStdout(), W.Outdoors())
		},
	}
	Cmd.Flags().StringVar(&T.Name, "tns-name", T.Name, "your full name, or your TNS user or bot name (or KOSHKA_TNS_NAME)")
	Cmd.Flags().Int64Var(&T.ID, "tns-id", T.ID, "your TNS user or bot ID; leave out to be a guest (or KOSHKA_TNS_ID)")
	Cmd.Flags().StringVar(&T.Type, "tns-type", T.Type, "guest, user or bot; guessed from --tns-id if left out (or KOSHKA_TNS_TYPE)")
	return Cmd
}

func NapCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "nap",
		Short: "Forget hunted cat-alogs, and go back to the ones Кошка came with",
		Args:  cobra.NoArgs,
		RunE: func(Cmd *cobra.Command, _ []string) error {
			Den, err := data.Den()
			if err != nil {
				return err
			}
			Litter, _ := filepath.Glob(filepath.Join(Den, "litter-*.db"))
			Litter = append(Litter, filepath.Join(Den, "koshka.db"))
			Swept := 0
			for _, Path := range Litter {
				switch err := os.Remove(Path); {
				case err == nil:
					Swept++
				case !os.IsNotExist(err):
					return err
				}
			}
			if Swept == 0 {
				fmt.Fprintln(Cmd.OutOrStdout(), "😴 Nothing to forget: Кошка is already using the cat-alogs it came with.")
			} else {
				fmt.Fprintln(Cmd.OutOrStdout(), "😴 The cat curls up and forgets its hunts. Back to the cat-alogs it came with.")
			}
			return nil
		},
	}
}

func SniffCmd() *cobra.Command {
	var (
		AsJSON bool
		In     []string
	)
	Cmd := &cobra.Command{
		Use:   "sniff <query>",
		Short: "Search every cat-alog, without the TUI",
		Long: `Search every cat-alog for objects whose names or aliases contain the query,
and print what turns up as a table, or as JSON for scripts.`,
		Example: `# Everything near 1935:
koshka sniff 1935

# Full records, as JSON:
koshka sniff "SGR 1935" --json

# Only pulsars and magnetars:
koshka sniff J1810 --in pulsars --in magnetars`,
		Args: cobra.ExactArgs(1),
		RunE: func(Cmd *cobra.Command, Args []string) error {
			Kittens, err := PickKittens(In)
			if err != nil {
				return err
			}
			Litter := data.WholeLitter{Kittens: Kittens}
			Out := Cmd.OutOrStdout()
			if AsJSON {
				Records, err := Litter.Records(Args[0])
				if err != nil {
					return err
				}
				Enc := json.NewEncoder(Out)
				Enc.SetIndent("", "  ")
				return Enc.Encode(Records)
			}
			W, err := Wardrobe(CoatName)
			if err != nil {
				return err
			}
			Rows, err := Litter.Search(Args[0])
			if err != nil {
				return err
			}
			if len(Rows) == 0 {
				return fmt.Errorf("the cat sniffed around, but found nothing matching %q", Args[0])
			}
			_, err = lip.Fprintln(Out, SniffTable(Litter, Rows, W.Outdoors()))
			return err
		},
	}
	Cmd.Flags().BoolVar(&AsJSON, "json", false, "print full records as JSON, keyed by cat-alog")
	Cmd.Flags().StringSliceVar(&In, "in", nil, "only sniff these cat-alogs (pulsars, rrats, frbs, magnetars, lpts)")
	return Cmd
}

func CoatsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "coats",
		Short: "List the coats (themes) the cat can wear",
		Long: `List every coat (theme) the cat can wear, with its dark and light pelts:
ink, accent, text and muted. Pick one with --coat, KOSHKA_COAT, or a line
like coat = "tabby" in the config file, and change coats in the TUI with
Ctrl+T. Custom coats go in the config file too:

    coat  = "midnight"
    light = "auto"   # auto, dark or light: which pelt to show

    [coats.midnight]
    dark  = { ink = "#000000", accent = "#7AA2F7", text = "#C0CAF5", muted = "#3B4261" }
    light = { ink = "#FFFFFF", accent = "#2E7DE9", text = "#3760BF", muted = "#A8AECB" }`,
		Args: cobra.NoArgs,
		RunE: func(Cmd *cobra.Command, _ []string) error {
			W, err := Wardrobe(CoatName)
			if err != nil {
				return err
			}
			S := W.Outdoors()
			Width := 0
			for _, Name := range W.Names() {
				Width = max(Width, len(Name))
			}
			Out := Cmd.OutOrStdout()
			lip.Fprintln(Out, S.Quiet.Render(fmt.Sprintf("  %-*s  %-8s  %s", Width, "", "dark", "light")))
			for i, C := range W.Coats {
				Mark := "  "
				if i == W.Worn {
					Mark = "😺"
				}
				lip.Fprintf(Out, "%s%-*s  %s  %s\n", Mark, Width, C.Name, Swatch(C.Dark), Swatch(C.Light))
			}
			lip.Fprintln(Out)
			lip.Fprintln(Out, S.Quiet.Render("Pelt: "+W.Light+" · Config: "+W.Path))
			return nil
		},
	}
}

// Pick out the cat-alogs with these table names; all of them if none are named.
func PickKittens(Names []string) ([]data.Catalog, error) {
	if len(Names) == 0 {
		return data.Kittens(), nil
	}
	var Picked []data.Catalog
	for _, Name := range Names {
		i := slices.IndexFunc(data.Kittens(), func(K data.Catalog) bool {
			return strings.EqualFold(K.Scent().Table, Name)
		})
		if i < 0 {
			return nil, fmt.Errorf("no such cat-alog %q", Name)
		}
		Picked = append(Picked, data.Kittens()[i])
	}
	return Picked, nil
}

// Lay out sniffed rows as a table for the terminal.
func SniffTable(Litter data.WholeLitter, Rows []data.Row, S Sass) string {
	Cols := Litter.Columns()
	Headers := make([]string, len(Cols))
	for i, C := range Cols {
		Headers[i] = C.Title
	}
	T := ltable.New().
		Border(lip.RoundedBorder()).
		BorderStyle(S.Quiet).
		Headers(Headers...).
		StyleFunc(func(Row, Col int) lip.Style {
			if Row == ltable.HeaderRow {
				return S.TableColumn.Padding(0, 1)
			}
			return lip.NewStyle().Padding(0, 1)
		})
	for _, R := range Rows {
		Cells := make([]string, len(Cols))
		for i, C := range Cols {
			Cells[i] = R[C.Key]
		}
		T.Row(Cells...)
	}
	return T.String()
}

// Is this writer a terminal the cat can draw on?
func IsTerminal(F any) bool {
	File, ok := F.(*os.File)
	return ok && term.IsTerminal(File.Fd())
}
