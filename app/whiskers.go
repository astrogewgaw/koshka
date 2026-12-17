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
			return TheCatMeows(Debug || os.Getenv("KOSHKA_DEBUG") != "")
		},
	}
	Root.PersistentFlags().StringVar(&data.LitterPath, "db", "", "use this litter box (SQLite database) instead of the usual one")
	Root.Flags().BoolVar(&Debug, "debug", false, "log to koshka.log (or set KOSHKA_DEBUG)")
	Root.AddCommand(HuntCmd(), NapCmd(), SniffCmd())
	return Root
}

// Run the cat, and its whiskers.
func Whiskers() error {
	return fang.Execute(context.Background(), WhiskerCmd(), fang.WithColorSchemeFunc(Fur))
}

// The colours of the cat's fur, for help and errors.
func Fur(C lip.LightDarkFunc) fang.ColorScheme {
	S := fang.DefaultColorScheme(C)
	Red, Cream := lip.Color(C1), lip.Color(C2)
	S.Title = Red
	S.Program = Red
	S.Command = C(Red, Cream)
	S.ErrorHeader = [2]color.Color{Cream, Red}
	return S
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
			return Stalk(Cmd.Context(), Base, Out, Chosen, prey.Tracks{TNS: T}, Cmd.OutOrStdout())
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
			Rows, err := Litter.Search(Args[0])
			if err != nil {
				return err
			}
			if len(Rows) == 0 {
				return fmt.Errorf("the cat sniffed around, but found nothing matching %q", Args[0])
			}
			_, err = lip.Fprintln(Out, SniffTable(Litter, Rows))
			return err
		},
	}
	Cmd.Flags().BoolVar(&AsJSON, "json", false, "print full records as JSON, keyed by cat-alog")
	Cmd.Flags().StringSliceVar(&In, "in", nil, "only sniff these cat-alogs (pulsars, rrats, frbs, magnetars, lpts)")
	return Cmd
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
func SniffTable(Litter data.WholeLitter, Rows []data.Row) string {
	Cols := Litter.Columns()
	Headers := make([]string, len(Cols))
	for i, C := range Cols {
		Headers[i] = C.Title
	}
	T := ltable.New().
		Border(lip.RoundedBorder()).
		BorderStyle(lip.NewStyle().Foreground(lip.Color(C3))).
		Headers(Headers...).
		StyleFunc(func(Row, Col int) lip.Style {
			if Row == ltable.HeaderRow {
				return TableColumnStyle.Padding(0, 1)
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
