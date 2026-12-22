package rails

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// schema is db/schema.rb as verify reads it: every table and its columns.
type schema struct {
	tables map[string][]column
	order  []string
}

type column struct {
	name string
	typ  string
}

var (
	schemaDefine = regexp.MustCompile(`^ActiveRecord::Schema(\[[0-9.]+\])?\.define\(.*\) do$`)
	createTable  = regexp.MustCompile(`^create_table "([^"]+)"(, .*)? do \|t\|$`)
	// A primary key other than id is written on create_table, not as a column.
	primaryKey = regexp.MustCompile(`(?:^|, )primary_key: "([^"]+)"`)
	keyType    = regexp.MustCompile(`(?:^|, )id: :([a-z_]+)`)
	columnLine = regexp.MustCompile(`^t\.([a-z_]+) "([^"]+)"(, .*)?$`)
	// t.column "name", "sql type" — MySQL's enum and set, for example.
	typedColumn = regexp.MustCompile(`^t\.column "([^"]+)", "([a-z_]+)[^"]*"(, .*)?$`)
	// Inside a table, the dumper writes indexes and constraints the way it
	// writes columns, so these are matched first.
	ignoredInTable = regexp.MustCompile(`^t\.(index|check_constraint|exclusion_constraint|unique_constraint) `)
	ignoredLine    = regexp.MustCompile(`^(add_foreign_key|add_index|add_check_constraint|enable_extension|create_enum|create_schema|create_virtual_table|execute) `)
)

// keyTypes gives a primary key whose type db/schema.rb leaves out the type
// the app's database gives it by default: integer in SQLite, bigint in the
// others Rails supports.
func (s *schema) keyTypes(adapter string) {
	typ := "bigint"
	if adapter == "sqlite3" {
		typ = "integer"
	}
	for table, cols := range s.tables {
		for i := range cols {
			if cols[i].typ == "" {
				s.tables[table][i].typ = typ
			}
		}
	}
}

// readSchema reads db/schema.rb as the schema dumper writes it. A line it
// does not understand is an error, not a line it skips: a table or column it
// passed over would be one verify does not check. A project with only
// db/structure.sql is told that it is not read yet.
func readSchema(root string) (*schema, error) {
	path := filepath.Join(root, "db", "schema.rb")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		if _, serr := os.Stat(filepath.Join(root, "db", "structure.sql")); serr == nil {
			return nil, fmt.Errorf("db/structure.sql is not read yet; only db/schema.rb is")
		}
		return nil, fmt.Errorf("no db/schema.rb")
	}
	if err != nil {
		return nil, err
	}

	s := &schema{tables: map[string][]column{}}
	table := ""
	sc := bufio.NewScanner(bytes.NewReader(data))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
		case schemaDefine.MatchString(line):
		case line == "end":
			table = ""
		case createTable.MatchString(line):
			m := createTable.FindStringSubmatch(line)
			table = m[1]
			s.tables[table] = nil
			s.order = append(s.order, table)
			if pk := primaryKey.FindStringSubmatch(m[2]); pk != nil {
				typ := "" // the database's default key type: see keyTypes
				if t := keyType.FindStringSubmatch(m[2]); t != nil {
					typ = t[1]
				}
				s.tables[table] = append(s.tables[table], column{name: pk[1], typ: typ})
			}
		case table != "" && ignoredInTable.MatchString(line):
		case table != "" && typedColumn.MatchString(line):
			m := typedColumn.FindStringSubmatch(line)
			s.tables[table] = append(s.tables[table], column{name: m[1], typ: m[2]})
		case table != "" && columnLine.MatchString(line):
			m := columnLine.FindStringSubmatch(line)
			s.tables[table] = append(s.tables[table], column{name: m[2], typ: m[1]})
		case ignoredLine.MatchString(line):
		default:
			return nil, fmt.Errorf("db/schema.rb:%d: a line verify does not read: %s", n, line)
		}
	}
	return s, nil
}
