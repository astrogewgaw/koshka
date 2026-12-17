package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/astrogewgaw/koshka/data"
	"github.com/astrogewgaw/koshka/data/prey"
)

func Whisker(T *testing.T, Args ...string) (string, error) {
	T.Helper()
	Cmd := WhiskerCmd()
	var Out bytes.Buffer
	Cmd.SetOut(&Out)
	Cmd.SetErr(&Out)
	Cmd.SetArgs(Args)
	err := Cmd.Execute()
	return Out.String(), err
}

func TestHuntersSkipFRBsWithoutTNS(T *testing.T) {
	Chosen, Warnings, err := ChooseHunters(nil, prey.TNS{})
	if err != nil {
		T.Fatal(err)
	}
	for _, H := range Chosen {
		if H.Catalog == "frbs" {
			T.Error("without TNS credentials, a full hunt should skip FRBs")
		}
	}
	if len(Chosen) != len(prey.Hunters)-1 || len(Warnings) != 1 {
		T.Errorf("got %d hunters and %d warnings", len(Chosen), len(Warnings))
	}

	Chosen, _, _ = ChooseHunters(nil, prey.TNS{BotID: "1", BotName: "cat", APIKey: "k"})
	if len(Chosen) != len(prey.Hunters) {
		T.Error("with TNS credentials, a full hunt should include FRBs")
	}

	Chosen, _, err = ChooseHunters([]string{"RRATs", "rrats", "lpts"}, prey.TNS{})
	if err != nil || len(Chosen) != 2 {
		T.Errorf("named hunters should be deduplicated: got %d, %v", len(Chosen), err)
	}
	if _, _, err := ChooseHunters([]string{"dogs"}, prey.TNS{}); err == nil {
		T.Error("hunting dogs should fail")
	}
}

func TestSniff(T *testing.T) {
	Out, err := Whisker(T, "sniff", "1935")
	if err != nil {
		T.Fatal(err)
	}
	for _, Want := range []string{"SGR 1935+2154", "Magnetars", "ASKAP J1935+2148", "LPTs", "J1935+2154"} {
		if !strings.Contains(Out, Want) {
			T.Errorf("sniffing 1935 should find %q", Want)
		}
	}

	Out, err = Whisker(T, "sniff", "1935", "--in", "lpts", "--json")
	if err != nil {
		T.Fatal(err)
	}
	var Found map[string][]map[string]any
	if err := json.Unmarshal([]byte(Out), &Found); err != nil {
		T.Fatal(err)
	}
	if len(Found) != 1 || len(Found["lpts"]) != 1 || Found["lpts"][0]["NAME"] != "ASKAP J1935+2148" {
		T.Errorf("sniffing only LPTs as JSON found %v", Found)
	}

	if _, err := Whisker(T, "sniff", "no such thing anywhere"); err == nil {
		T.Error("sniffing for nothing should fail")
	}
	if _, err := Whisker(T, "sniff", "J1", "--in", "dogs"); err == nil {
		T.Error("sniffing a cat-alog that doesn't exist should fail")
	}
}

func TestNap(T *testing.T) {
	Den, err := data.Den()
	if err != nil {
		T.Fatal(err)
	}
	os.MkdirAll(Den, 0o755)
	Fresh := filepath.Join(Den, "koshka.db")
	os.WriteFile(Fresh, []byte("a fresh catch"), 0o644)

	Out, err := Whisker(T, "nap")
	if err != nil {
		T.Fatal(err)
	}
	if _, err := os.Stat(Fresh); !os.IsNotExist(err) {
		T.Error("napping should forget the hunted litter box")
	}
	if !strings.Contains(Out, "forgets its hunts") {
		T.Errorf("the cat should say it napped, said %q", Out)
	}
	Out, _ = Whisker(T, "nap")
	if !strings.Contains(Out, "Nothing to forget") {
		T.Errorf("napping twice should have nothing to forget, said %q", Out)
	}
}
