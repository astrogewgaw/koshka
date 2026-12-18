// Package prey hunts down cat-alogs from their upstream sources, and stashes
// them in Кошка's litter box.
package prey

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/astrogewgaw/koshka/data"
	"gorm.io/gorm"
)

const UserAgent = "koshka (+https://github.com/astrogewgaw/koshka)"

// What a hunt brings back: every row of one cat-alog.
type Catch struct {
	Catalog string // Table name, e.g. "pulsars".
	Model   any    // A pointer to the model, e.g. &data.Pulsar{}.
	Extras  []any  // Models for tables that hang off the main one, e.g. &data.LPTMeasurement{}.
	Rows    any    // A slice of the model.
	Count   int
	Source  string
	Version string
}

// Who is asking the Transient Name Server. Anyone can be a guest, as long as
// they give their full name; registered users and bots give their ID too.
type TNS struct {
	ID   int64  // 0 for guests.
	Type string // "guest", "user" or "bot".
	Name string // A guest's full name, or the user's or bot's TNS name.
}

func (T TNS) Ok() bool { return strings.TrimSpace(T.Name) != "" }

// Fill in the type, if it was left out: a guest without an ID, a user with one.
func (T TNS) Settled() TNS {
	if T.Type == "" {
		T.Type = "guest"
		if T.ID != 0 {
			T.Type = "user"
		}
	}
	return T
}

// Who is asking the TNS, from the environment.
func TNSFromEnv() TNS {
	ID, _ := strconv.ParseInt(os.Getenv("KOSHKA_TNS_ID"), 10, 64)
	return TNS{
		ID:   ID,
		Type: os.Getenv("KOSHKA_TNS_TYPE"),
		Name: os.Getenv("KOSHKA_TNS_NAME"),
	}
}

type Tracks struct {
	Client *http.Client
	TNS    TNS
}

// A hunter knows how to catch one cat-alog.
type Hunter struct {
	Catalog string // Table name.
	Name    string // Friendly name.
	Hunt    func(ctx context.Context, T Tracks) (*Catch, error)
}

// Every hunter, in the order the tabs appear.
var Hunters = []Hunter{
	{"pulsars", "the ATNF Pulsar Catalogue", HuntATNF},
	{"rrats", "the RRATalog", HuntRRATalog},
	{"frbs", "the Transient Name Server", HuntTNS},
	{"magnetars", "the McGill Magnetar Catalog", HuntMcGill},
	{"lpts", "the LPT catalogue", HuntLPTs},
}

// Every model in the litter box.
func Models() []any {
	return []any{&data.Pulsar{}, &data.RRAT{}, &data.FRB{}, &data.Magnetar{}, &data.LPT{}, &data.LPTMeasurement{}, &data.Provenance{}}
}

func FindHunter(Catalog string) (Hunter, error) {
	for _, H := range Hunters {
		if H.Catalog == Catalog {
			return H, nil
		}
	}
	var Known []string
	for _, H := range Hunters {
		Known = append(Known, H.Catalog)
	}
	return Hunter{}, fmt.Errorf("no such cat-alog %q (try one of %v)", Catalog, Known)
}

// Fetch a URL, failing loudly on anything but a 200.
func Pounce(ctx context.Context, T Tracks, Req *http.Request) ([]byte, error) {
	Req = Req.WithContext(ctx)
	if Req.Header.Get("User-Agent") == "" {
		Req.Header.Set("User-Agent", UserAgent)
	}
	Client := T.Client
	if Client == nil {
		Client = &http.Client{Timeout: 5 * time.Minute}
	}
	Resp, err := Client.Do(Req)
	if err != nil {
		return nil, err
	}
	defer Resp.Body.Close()
	Body, err := io.ReadAll(io.LimitReader(Resp.Body, 512<<20))
	if err != nil {
		return nil, err
	}
	if Resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s answered %s", Req.URL, Resp.Status)
	}
	return Body, nil
}

func PounceURL(ctx context.Context, T Tracks, URL string) ([]byte, error) {
	Req, err := http.NewRequest(http.MethodGet, URL, nil)
	if err != nil {
		return nil, err
	}
	return Pounce(ctx, T, Req)
}

// Replace a cat-alog's table with a fresh catch, and note where it came from.
func Stash(DB *gorm.DB, C *Catch) error {
	if C.Count == 0 {
		return fmt.Errorf("the %s hunt came back empty; refusing to stash it", C.Catalog)
	}
	return DB.Transaction(func(Tx *gorm.DB) error {
		Models := append([]any{C.Model}, C.Extras...)
		if err := Tx.Migrator().DropTable(Models...); err != nil {
			return err
		}
		if err := Tx.AutoMigrate(Models...); err != nil {
			return err
		}
		if err := Tx.CreateInBatches(C.Rows, 50).Error; err != nil {
			return err
		}
		if err := Tx.AutoMigrate(&data.Provenance{}); err != nil {
			return err
		}
		return Tx.Save(&data.Provenance{
			CATALOG: C.Catalog,
			SOURCE:  C.Source,
			VERSION: C.Version,
			ROWS:    int64(C.Count),
			FETCHED: time.Now().UTC(),
		}).Error
	})
}

// What happened to each hunter, for showing progress.
type Event struct {
	Hunter Hunter
	Catch  *Catch // Set when the hunt worked.
	Err    error  // Set when the hunt failed.
	Done   bool   // False when the hunt is just starting.
}

// Copy the base litter box to Out, then replace the chosen cat-alogs with fresh catches.
// Cat-alogs whose hunts fail keep their old rows. Out is written atomically.
func Restock(ctx context.Context, Base, Out string, Chosen []Hunter, T Tracks, Progress func(Event)) error {
	if Progress == nil {
		Progress = func(Event) {}
	}
	if err := os.MkdirAll(filepath.Dir(Out), 0o755); err != nil {
		return err
	}
	Tmp, err := os.CreateTemp(filepath.Dir(Out), ".koshka-*.db")
	if err != nil {
		return err
	}
	TmpPath := Tmp.Name()
	defer os.Remove(TmpPath)

	Src, err := os.Open(Base)
	if err != nil {
		Tmp.Close()
		return err
	}
	_, err = io.Copy(Tmp, Src)
	Src.Close()
	if err := Tmp.Close(); err != nil {
		return err
	}
	if err != nil {
		return err
	}

	DB, err := data.OpenQuietly(TmpPath)
	if err != nil {
		return err
	}
	Caught := 0
	for _, H := range Chosen {
		Progress(Event{Hunter: H})
		C, err := H.Hunt(ctx, T)
		if err == nil {
			err = Stash(DB, C)
		}
		if err == nil {
			Caught++
		}
		Progress(Event{Hunter: H, Catch: C, Err: err, Done: true})
		if ctx.Err() != nil {
			break
		}
	}
	// Every cat-alog gets a table, even one whose hunt has never worked.
	if err := DB.AutoMigrate(Models()...); err != nil {
		return err
	}
	if err := DB.Exec("VACUUM").Error; err != nil {
		return err
	}
	if SQL, err := DB.DB(); err == nil {
		SQL.Close()
	}
	if Caught == 0 {
		return fmt.Errorf("every hunt came back empty-pawed")
	}
	if err := os.Chmod(TmpPath, 0o644); err != nil {
		return err
	}
	return os.Rename(TmpPath, Out)
}
