// Hairball coughs up a fresh litter box: it hunts down every cat-alog from its
// upstream source and writes the database that gets baked into Кошка.
//
//	go run ./cmd/hairball                  # Restock every cat-alog in data/koshka.db.
//	go run ./cmd/hairball rrats magnetars  # Restock just these.
//
// FRBs come from the TNS, which wants to know who is downloading them: set
// KOSHKA_TNS_NAME to your full name (and KOSHKA_TNS_ID, KOSHKA_TNS_TYPE if you
// have a TNS account or bot). Without it, the FRB table is left as it was.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"github.com/astrogewgaw/koshka/data/prey"
)

func main() {
	Out := flag.String("o", "data/koshka.db", "where to cough up the litter box")
	Base := flag.String("base", "", "litter box to start from (default: the output file)")
	flag.Parse()
	if *Base == "" {
		*Base = *Out
	}

	Chosen := prey.Hunters
	if flag.NArg() > 0 {
		Chosen = nil
		for _, Name := range flag.Args() {
			H, err := prey.FindHunter(Name)
			if err != nil {
				fmt.Fprintln(os.Stderr, "hairball:", err)
				os.Exit(2)
			}
			Chosen = append(Chosen, H)
		}
	}

	ctx, Stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer Stop()

	Failed := false
	err := prey.Restock(ctx, *Base, *Out, Chosen, prey.Tracks{TNS: prey.TNSFromEnv()}, func(E prey.Event) {
		switch {
		case !E.Done:
			fmt.Printf("🐾 Stalking %s...\n", E.Hunter.Name)
		case E.Err != nil:
			Failed = true
			fmt.Printf("🙀 %s got away: %v\n", strings.ToUpper(E.Hunter.Name[:1])+E.Hunter.Name[1:], E.Err)
		default:
			fmt.Printf("😼 Caught %d %s (version %s).\n", E.Catch.Count, E.Hunter.Catalog, E.Catch.Version)
		}
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "hairball:", err)
		os.Exit(1)
	}
	fmt.Println("🧶 Coughed up", *Out)
	if Failed {
		os.Exit(1)
	}
}
