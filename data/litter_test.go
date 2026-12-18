package data

import (
	"os"
	"slices"
	"testing"
)

func TestMain(M *testing.M) {
	// Keep the test cat's den away from the real one.
	Den, err := os.MkdirTemp("", "koshka-den-*")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_CACHE_HOME", Den)
	Code := M.Run()
	os.RemoveAll(Den)
	os.Exit(Code)
}

func TestEveryKittenHasRows(T *testing.T) {
	for _, K := range Kittens() {
		Rows, err := K.Search("")
		if err != nil {
			T.Errorf("%s: %v", K.Name(), err)
			continue
		}
		// The embedded litter box may not have FRBs, if it was built without TNS credentials.
		if len(Rows) == 0 && K.Name() != "FRBs" {
			T.Errorf("%s: no rows in the embedded litter box", K.Name())
		}
		for _, Col := range K.Columns() {
			if len(Rows) > 0 {
				if _, ok := Rows[0][Col.Key]; !ok {
					T.Errorf("%s: rows are missing the %q column", K.Name(), Col.Key)
				}
			}
		}
	}
}

func TestPulsarSearch(T *testing.T) {
	Rows, err := Pulsars{}.Search("J0437")
	if err != nil {
		T.Fatal(err)
	}
	if len(Rows) != 1 || Rows[0]["PSRJ"] != "J0437-4715" {
		T.Errorf("searching for J0437 found %v", Rows)
	}
	// B names and associations are sniffed out too.
	Rows, _ = Pulsars{}.Search("B0531+21")
	if len(Rows) != 1 || Rows[0]["PSRJ"] != "J0534+2200" {
		T.Errorf("searching for the Crab's B name found %v", Rows)
	}
}

func TestLikeIsLiteral(T *testing.T) {
	// "_" and "%" are wildcards in SQL; the cat should treat them as plain text.
	Rows, err := Pulsars{}.Search("%")
	if err != nil {
		T.Fatal(err)
	}
	if len(Rows) != 0 {
		T.Errorf("searching for a literal %% found %d pulsars", len(Rows))
	}
}

func TestWholeLitterSearchesEverything(T *testing.T) {
	W := WholeLitter{Kittens()}
	Found, err := W.Sightings("1935")
	if err != nil {
		T.Fatal(err)
	}
	var Cats []string
	for _, S := range Found {
		if !slices.Contains(Cats, S.CATALOG.String) {
			Cats = append(Cats, S.CATALOG.String)
		}
	}
	for _, Want := range []string{"Magnetars", "LPTs"} {
		if !slices.Contains(Cats, Want) {
			T.Errorf("searching the whole litter for 1935 found nothing in %s (found %v)", Want, Cats)
		}
	}

	All, err := W.Search("")
	if err != nil {
		T.Fatal(err)
	}
	Sum := 0
	for _, K := range Kittens() {
		Rows, _ := K.Search("")
		Sum += len(Rows)
	}
	if len(All) != Sum {
		T.Errorf("the whole litter has %d rows, but the kittens have %d", len(All), Sum)
	}

	Records, err := W.Records("1935")
	if err != nil {
		T.Fatal(err)
	}
	if Count(Records) != len(Found) {
		T.Errorf("saved %d records but sighted %d", Count(Records), len(Found))
	}
}
