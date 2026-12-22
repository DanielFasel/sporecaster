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
	columnLine   = regexp.MustCompile(`^t\.([a-z_]+) "([^"]+)"(, .*)?$`)
	ignoredLine  = regexp.MustCompile(`^(t\.index |t\.check_constraint |add_foreign_key |add_index |enable_extension |create_enum |execute )`)
)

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
			table = createTable.FindStringSubmatch(line)[1]
			s.tables[table] = nil
			s.order = append(s.order, table)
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
