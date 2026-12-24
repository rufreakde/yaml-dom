package compiler

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	_ "modernc.org/sqlite" // pure Go, so yamldom stays a single binary
)

var selectRe = regexp.MustCompile(`(?is)^\s*(select|with)\b`)

// runQuery reads a Query file's rows at build time. The database is opened
// read-only. Each row is a map keyed by column name; NULL is a missing value.
func runQuery(dbPath, query string) ([]any, error) {
	if !selectRe.MatchString(query) {
		return nil, fmt.Errorf("$query must be a SELECT; yamldom never writes to a database")
	}
	if _, err := os.Stat(dbPath); err != nil {
		return nil, fmt.Errorf("database %s does not exist", filepath.Base(dbPath))
	}
	abs, err := filepath.Abs(dbPath)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "file:///"+strings.TrimPrefix(filepath.ToSlash(abs), "/")+"?mode=ro")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	out := []any{}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := map[string]any{}
		for i, c := range cols {
			switch v := vals[i].(type) {
			case nil: // NULL: the field is missing
			case int64:
				row[c] = int(v)
			case []byte:
				row[c] = string(v)
			default:
				row[c] = v
			}
		}
		out = append(out, row)
	}
	return out, rows.Err()
}
