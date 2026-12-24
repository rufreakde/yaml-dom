package compiler

import (
	"database/sql"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
	_ "modernc.org/sqlite" // pure Go, so yamldom stays a single binary
)

var selectRe = regexp.MustCompile(`(?is)^\s*(select|with)\b`)

// runQuery reads a Query file's rows at build time. The database is opened
// read-only. Each row is a map keyed by column name; NULL is a missing value.
func runQuery(f *File, dbN, queryN *yaml.Node) ([]any, error) {
	query := queryN.Value
	dbPath := filepath.Join(f.Base, filepath.FromSlash(dbN.Value))
	if !selectRe.MatchString(query) {
		word := strings.ToUpper(strings.Fields(query + " ?")[0])
		return nil, f.prob(queryN, "query-not-select", "`$query` must be a SELECT, and this starts with %s", word).label("not a SELECT").
			help("yamldom only ever reads a database, at build time. Change the data with your own tools; here, select the rows a page should show.").
			example("$query: SELECT name, price FROM products ORDER BY name")
	}
	if _, err := os.Stat(dbPath); err != nil {
		pr := f.prob(dbN, "database-not-found", "the database `%s` does not exist", dbN.Value).label("no such file")
		var names []string
		if entries, err := os.ReadDir(filepath.Dir(dbPath)); err == nil {
			for _, e := range entries {
				if ext := strings.ToLower(filepath.Ext(e.Name())); ext == ".sqlite" || ext == ".db" || ext == ".sqlite3" {
					names = append(names, filepath.ToSlash(filepath.Join(filepath.Dir(dbN.Value), e.Name())))
				}
			}
		}
		if best := closest(dbN.Value, names); best != "" {
			return nil, pr.help("the path is read from the folder that holds index.yaml. Did you mean `%s`?", best).replace(best)
		}
		return nil, pr.help("the path is read from the folder that holds index.yaml. Put the SQLite file there, usually under data/.").
			example("$db: data/shop.sqlite")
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
		return nil, f.prob(queryN, "query-failed", "the database did not accept the query: %s", strings.TrimPrefix(err.Error(), "SQL logic error: ")).label("rejected").
			help("try the query on its own until it returns the rows you expect, then paste it here.").
			example("sqlite3 %s \"SELECT name FROM sqlite_master WHERE type = 'table'\"", dbN.Value)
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
