package compiler

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func makeDB(t *testing.T, path string, statements ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, s := range statements {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
}

func TestQueryFile(t *testing.T) {
	files := map[string]string{
		"components/row.comp.yaml": `$inputs:
  name: string
  stock: number
  badge: { type: string, optional: true }
$root:
  li:
    dataStock: ${stock}
    $content:
      - ${name}
      - $if: ${badge}
        $content:
          - em: ${badge}
`,
		"components/list.comp.yaml": "$root:\n  ul:\n    - $slot: rows\n",
		"features/items.feature.yaml": `$import:
  items: data/items.query.yaml
  list: components/list.comp.yaml
  row: components/row.comp.yaml
$content:
  - list:
      $slots:
        rows:
          - $each: item in ${items}
            $key: item.slug
            $content:
              - row:
                  name: ${item.name}
                  stock: ${item.stock}
                  badge: ${item.badge}
`,
		"data/items.query.yaml": "$db: data/shop.sqlite\n$query: SELECT slug, name, stock, badge FROM items ORDER BY position\n",
		"index.yaml":            "$import:\n  items: features/items.feature.yaml\n$body:\n  - items: {}\n",
	}
	dir := project(t, files)
	dbPath := filepath.Join(dir, "data", "shop.sqlite")
	makeDB(t, dbPath,
		"CREATE TABLE items (slug TEXT, name TEXT, stock INTEGER, badge TEXT, position INTEGER)",
		"INSERT INTO items VALUES ('b', 'Beta', 0, NULL, 2), ('a', 'Alpha', 7, 'New', 1)",
	)
	if _, err := Build(dir, true); err != nil {
		t.Fatal(err)
	}
	html, _ := os.ReadFile(filepath.Join(dir, "dist", "index.html"))
	// Rows arrive in query order; a number stays a number; NULL is a missing value.
	wantContains(t, string(html),
		`<li id="index-items-row-a" data-stock="7" data-yd="row">Alpha<em>New</em></li><li id="index-items-row-b" data-stock="0" data-yd="row">Beta</li>`)

	before, _ := os.ReadFile(dbPath)
	write := func(query string) string {
		files["data/items.query.yaml"] = "$db: data/shop.sqlite\n$query: " + query + "\n"
		d := project(t, files)
		os.WriteFile(filepath.Join(d, "data", "shop.sqlite"), before, 0o644)
		return d
	}
	_, err := Build(write("DELETE FROM items"), false)
	wantErr(t, err, "$query must be a SELECT")
	_, err = Build(write("SELECT nope FROM items"), false)
	wantErr(t, err, "data/items.query.yaml:2")

	files["data/items.query.yaml"] = "$db: data/missing.sqlite\n$query: SELECT 1\n"
	_, err = Build(project(t, files), false)
	wantErr(t, err, "database missing.sqlite does not exist")
}
