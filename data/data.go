package data

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// A column in a cat-alog's table.
type Column struct {
	Key   string // Key into a Row.
	Title string // What the column header says.
	Width int    // How wide the column is, in cells.
}

// A row of a cat-alog, already formatted for display.
type Row map[string]string

// Every cat-alog Кошка knows how to read.
type Catalog interface {
	Name() string                       // "Pulsars": the name on the tab.
	Noun() string                       // "pulsars": used in the footer and "No pulsars found."
	Columns() []Column                  // The columns shown in the table.
	Legend() string                     // What the columns mean.
	Search(Query string) ([]Row, error) // Formatted rows matching the query.
	Records(Query string) (any, error)  // Full records matching the query, for saving.
}

// The pattern for a case-insensitive "contains" search.
func Like(Query string) string {
	Query = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(strings.TrimSpace(Query))
	return "%" + Query + "%"
}

// Sniff out the rows of a model whose name columns contain the query.
func Sniff(Model any, Into any, Query string, Cols ...string) error {
	DB, err := Litterbox()
	if err != nil {
		return err
	}
	Tx := DB.Model(Model)
	if strings.TrimSpace(Query) != "" {
		Where := make([]string, len(Cols))
		Args := make([]any, len(Cols))
		for i, Col := range Cols {
			Where[i] = Col + ` LIKE ? ESCAPE '\'`
			Args[i] = Like(Query)
		}
		Tx = Tx.Where(strings.Join(Where, " OR "), Args...)
	}
	return Tx.Find(Into).Error
}

// Save whatever a cat-alog finds to a JSON file.
func SaveSearch(C Catalog, Query, Path string) error {
	Records, err := C.Records(Query)
	if err != nil {
		return err
	}
	Bytes, err := json.MarshalIndent(Records, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(Path, Bytes, 0o644)
}

// Format a nullable float for display; missing values are left blank.
func (NF NullFloat) Format(Verb string) string {
	if !NF.Valid {
		return ""
	}
	return fmt.Sprintf(Verb, NF.Float64)
}

// Format a nullable string for display; missing values are left blank.
func (NS NullString) Format() string {
	if !NS.Valid {
		return ""
	}
	return NS.String
}

type NullBool struct{ sql.NullBool }
type NullInt struct{ sql.NullInt64 }
type NullFloat struct{ sql.NullFloat64 }
type NullString struct{ sql.NullString }

func (NB NullBool) MarshalJSON() ([]byte, error) {
	if NB.Valid {
		return json.Marshal(NB.Bool)
	}
	return json.Marshal(nil)
}

func (NB *NullBool) UnmarshalJSON(data []byte) error {
	var b *bool
	if err := json.Unmarshal(data, &b); err != nil {
		return err
	}
	if b != nil {
		NB.Bool = *b
		NB.Valid = true
	} else {
		NB.Valid = false
	}
	return nil
}

func (NI NullInt) MarshalJSON() ([]byte, error) {
	if NI.Valid {
		return json.Marshal(NI.Int64)
	}
	return json.Marshal(nil)
}

func (NI *NullInt) UnmarshalJSON(data []byte) error {
	var i *int64
	if err := json.Unmarshal(data, &i); err != nil {
		return err
	}
	if i != nil {
		NI.Int64 = *i
		NI.Valid = true
	} else {
		NI.Valid = false
	}
	return nil
}

func (NF NullFloat) MarshalJSON() ([]byte, error) {
	if NF.Valid {
		return json.Marshal(NF.Float64)
	}
	return json.Marshal(nil)
}

func (NF *NullFloat) UnmarshalJSON(data []byte) error {
	var f *float64
	if err := json.Unmarshal(data, &f); err != nil {
		return err
	}
	if f != nil {
		NF.Float64 = *f
		NF.Valid = true
	} else {
		NF.Valid = false
	}
	return nil
}

func (NS NullString) MarshalJSON() ([]byte, error) {
	if NS.Valid {
		return json.Marshal(NS.String)
	}
	return json.Marshal(nil)
}

func (NS *NullString) UnmarshalJSON(data []byte) error {
	var s *string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s != nil {
		NS.String = *s
		NS.Valid = true
	} else {
		NS.Valid = false
	}
	return nil
}
