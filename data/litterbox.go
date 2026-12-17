package data

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

// The litter box: every cat-alog lives in this one SQLite database, baked into the binary.
//
//go:embed koshka.db
var EmbeddedLitter []byte

var (
	LitterPath string // Set this to use some other database instead.
	litterOnce sync.Once
	litterDB   *gorm.DB
	litterErr  error
)

// Where the cat keeps its things: ~/.cache/koshka on Linux.
func Den() (string, error) {
	Cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(Cache, "koshka"), nil
}

// Where `koshka hunt` drops freshly caught cat-alogs.
func FreshLitterPath() (string, error) {
	Dir, err := Den()
	if err != nil {
		return "", err
	}
	return filepath.Join(Dir, "koshka.db"), nil
}

// SQLite needs a file, so the embedded litter is unpacked into the den once.
// The file name carries the hash of the data, so a new release never reads stale litter.
func unpackEmbeddedLitter() (string, error) {
	Dir, err := Den()
	if err != nil {
		return "", err
	}
	Sum := sha256.Sum256(EmbeddedLitter)
	Path := filepath.Join(Dir, fmt.Sprintf("litter-%x.db", Sum[:6]))
	if _, err := os.Stat(Path); err == nil {
		return Path, nil
	}
	if err := os.MkdirAll(Dir, 0o755); err != nil {
		return "", err
	}
	Tmp, err := os.CreateTemp(Dir, "litter-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(Tmp.Name())
	if _, err := Tmp.Write(EmbeddedLitter); err != nil {
		Tmp.Close()
		return "", err
	}
	if err := Tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(Tmp.Name(), Path); err != nil {
		return "", err
	}
	// Litter from older releases is no longer needed.
	if Old, err := filepath.Glob(filepath.Join(Dir, "litter-*.db")); err == nil {
		for _, O := range Old {
			if O != Path {
				os.Remove(O)
			}
		}
	}
	return Path, nil
}

// Which litter box to use: an explicit one, then a freshly hunted one, then the embedded one.
func ChooseLitter() (string, error) {
	if LitterPath != "" {
		if _, err := os.Stat(LitterPath); err != nil {
			return "", fmt.Errorf("no litter box at %s: %w", LitterPath, err)
		}
		return LitterPath, nil
	}
	if Fresh, err := FreshLitterPath(); err == nil {
		if _, err := os.Stat(Fresh); err == nil {
			return Fresh, nil
		}
	}
	return unpackEmbeddedLitter()
}

// Column names are the field names, lowercased: gorm's own naming splits out
// initialisms it knows, turning PARAMETER into pa_ram_eter.
type Namer struct{ schema.NamingStrategy }

func (Namer) ColumnName(_, Column string) string { return strings.ToLower(Column) }

// Open a database quietly, the way cats do everything.
func OpenQuietly(Path string) (*gorm.DB, error) {
	return gorm.Open(
		sqlite.Open(Path),
		&gorm.Config{
			PrepareStmt:            true,
			SkipDefaultTransaction: true,
			NamingStrategy:         Namer{},
			Logger:                 logger.Default.LogMode(logger.Silent),
		})
}

// The one shared connection to the litter box, opened on first use.
func Litterbox() (*gorm.DB, error) {
	litterOnce.Do(func() {
		var Path string
		if Path, litterErr = ChooseLitter(); litterErr == nil {
			litterDB, litterErr = OpenQuietly(Path)
		}
	})
	return litterDB, litterErr
}

// Where each cat-alog in the litter box came from.
type Provenance struct {
	CATALOG string `gorm:"primaryKey"`
	SOURCE  string
	VERSION string
	ROWS    int64
	FETCHED time.Time
}

// Where a cat-alog came from, if the litter box knows.
func Pedigree(Catalog string) (Provenance, error) {
	var P Provenance
	DB, err := Litterbox()
	if err != nil {
		return P, err
	}
	err = DB.Where("CATALOG = ?", Catalog).Limit(1).Find(&P).Error
	return P, err
}

// A short description of where a cat-alog came from, e.g. "ATNF 2.9.0".
func (P Provenance) Breed() string {
	Source := map[string]string{
		"pulsars":   "ATNF",
		"rrats":     "RRATalog",
		"frbs":      "TNS",
		"magnetars": "McGill",
		"lpts":      "LPT catalogue",
	}[P.CATALOG]
	Version := P.VERSION
	if Date, _, ok := strings.Cut(Version, " 00:00:00"); ok {
		Version = Date // The TNS dates its lists to the midnight they were made.
	}
	if Version == "web" || Version == "" {
		Version = "fetched " + P.FETCHED.Format("2006-01-02")
	}
	if Source == "" {
		return Version
	}
	return Source + " " + Version
}
