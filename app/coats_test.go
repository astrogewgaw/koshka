package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	lip "charm.land/lipgloss/v2"
)

// Give the cat a config file of its own (or none, if Text is empty).
func Burrowed(T *testing.T, Text string) {
	T.Helper()
	Dir := T.TempDir()
	T.Setenv("XDG_CONFIG_HOME", Dir)
	T.Setenv("KOSHKA_COAT", "")
	if Text == "" {
		return
	}
	if err := os.MkdirAll(filepath.Join(Dir, "koshka"), 0o755); err != nil {
		T.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(Dir, "koshka", "koshka.toml"), []byte(Text), 0o644); err != nil {
		T.Fatal(err)
	}
}

const Midnight = `
coat  = "tabby"
light = "dark"

[coats.midnight]
dark = { ink = "#000000", accent = "#7AA2F7", text = "#C0CAF5", muted = "#3B4261" }

[coats.tuxedo]
dark  = { ink = "#000", accent = "#444", text = "#FFF", muted = "#222" }
light = { ink = "15", accent = "250", text = "0", muted = "253" }
`

func TestTheCatHasCoatsWithoutAConfig(T *testing.T) {
	Burrowed(T, "")
	W, err := Wardrobe("")
	if err != nil {
		T.Fatal(err)
	}
	if W.Coat().Name != "koshka" || W.Light != "auto" || len(W.Coats) != len(Coats) {
		T.Errorf("with no config, the cat should wear its koshka coat; got %q (%s)", W.Coat().Name, W.Light)
	}
}

func TestTheCatPicksItsCoat(T *testing.T) {
	Burrowed(T, Midnight)
	W, err := Wardrobe("")
	if err != nil {
		T.Fatal(err)
	}
	if W.Coat().Name != "tabby" || W.Light != "dark" {
		T.Errorf("the config file should pick the tabby coat, dark; got %q (%s)", W.Coat().Name, W.Light)
	}
	T.Setenv("KOSHKA_COAT", "Siamese")
	if W, _ = Wardrobe(""); W.Coat().Name != "siamese" {
		T.Errorf("KOSHKA_COAT should beat the config file; got %q", W.Coat().Name)
	}
	if W, _ = Wardrobe("midnight"); W.Coat().Name != "midnight" {
		T.Errorf("--coat should beat KOSHKA_COAT; got %q", W.Coat().Name)
	}
}

func TestTheCatTailorsCoats(T *testing.T) {
	Burrowed(T, Midnight)
	W, err := Wardrobe("")
	if err != nil {
		T.Fatal(err)
	}
	if len(W.Coats) != len(Coats)+1 || W.Coats[len(W.Coats)-1].Name != "midnight" {
		T.Fatalf("the custom coat should come after the built-in ones: %v", W.Names())
	}
	Mid := W.Coats[W.Find("midnight")]
	if Mid.Light != Mid.Dark {
		T.Error("a coat with no light pelt should wear its dark one on light terminals")
	}
	Tux := W.Coats[W.Find("tuxedo")]
	if Tux.Dark.Text != lip.Color("#FFF") || Tux.Light.Accent != lip.Color("250") {
		T.Error("a custom coat should replace the built-in coat of the same name")
	}
	if W.Pelt(false) != W.Coat().Dark {
		T.Error(`light = "dark" should always show the dark pelt`)
	}
}

func TestTheCatHissesAtBadCoats(T *testing.T) {
	for Name, Text := range map[string]string{
		"bad colour":   "[coats.x]\ndark = { ink = \"#00\", accent = \"#111\", text = \"#222\", muted = \"#333\" }",
		"missing ink":  "[coats.x]\ndark = { accent = \"#111\", text = \"#222\", muted = \"#333\" }",
		"no pelts":     "[coats.x]",
		"bad light":    "light = \"dim\"",
		"typo":         "cote = \"tabby\"",
		"unknown coat": "coat = \"sphynx\"",
	} {
		T.Run(Name, func(T *testing.T) {
			Burrowed(T, Text)
			if _, err := Wardrobe(""); err == nil {
				T.Error("the cat should hiss")
			}
		})
	}

	Burrowed(T, "")
	_, err := Wardrobe("sphynx")
	if err == nil || !strings.Contains(err.Error(), "russian-blue") {
		T.Errorf("an unknown coat should list the ones there are, got %v", err)
	}
}
