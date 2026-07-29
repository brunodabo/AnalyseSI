package sqlgen

import (
	"fmt"
	"strings"

	"github.com/brunodabo/analysesi/internal/model"
)

// Syntax constants for SQL generation.
const (
	SyntaxMySQL      = "MySQL"
	SyntaxPostgreSQL = "PostgreSQL"
	SyntaxOracle     = "OracleDB"
	SyntaxSQLite     = "SQLite"
)

// Generator generates SQL DDL for a specific database syntax.
type Generator interface {
	// Name returns the syntax name.
	Name() string
	// DropTable returns the DROP TABLE statement.
	DropTable(tbl *model.Table) string
	// CreateTable returns the CREATE TABLE statement with inline FK.
	CreateTable(tbl *model.Table, mpd *model.MPDModel) string
	// ForeignKeys returns ALTER TABLE statements for FK constraints (empty if inline).
	ForeignKeys(tbl *model.Table, mpd *model.MPDModel) string
	// TypesWithoutSize returns the set of SQL types that should not have a size suffix.
	TypesWithoutSize() map[string]bool
}


// generators maps syntax names to their implementation.
var generators = map[string]Generator{}

func init() {
	register(MySQLGen{})
	register(PostgreSQLGen{})
	register(OracleGen{})
	register(SQLiteGen{})
}

func register(g Generator) {
	generators[g.Name()] = g
}

// GetGenerator returns the generator for the given syntax name.
func GetGenerator(syntax string) (Generator, error) {
	g, ok := generators[syntax]
	if !ok {
		available := make([]string, 0, len(generators))
		for name := range generators {
			available = append(available, name)
		}
		return nil, fmt.Errorf("unknown syntax %q (available: %s)", syntax, strings.Join(available, ", "))
	}
	return g, nil
}

// GenerateSQL generates SQL DDL statements from the physical data model.
func GenerateSQL(mpd *model.MPDModel, syntax string) string {
	gen, err := GetGenerator(syntax)
	if err != nil {
		return "-- Error: " + err.Error()
	}

	var sb strings.Builder
	for _, tbl := range mpd.Tables {
		sb.WriteString(gen.DropTable(tbl))
		sb.WriteString("\n")
		sb.WriteString(gen.CreateTable(tbl, mpd))
		sb.WriteString("\n")
	}

	for _, tbl := range mpd.Tables {
		fk := gen.ForeignKeys(tbl, mpd)
		if fk != "" {
			sb.WriteString(fk)
		}
	}

	return sb.String()
}

// refPK returns the column to reference in the referenced table.
// If the referenced table contains a column with the same name as the FK
// column, that column is used (règle « la FK référence la colonne du même
// nom ») ; sinon la clé primaire de la table est utilisée.
func refPK(mpd *model.MPDModel, refTable, colName string) string {
	refTbl := mpd.GetTable(refTable)
	if refTbl == nil {
		return colName
	}
	for _, c := range refTbl.Columns {
		if c.Name == colName {
			return colName
		}
	}
	if len(refTbl.PrimaryKeys) > 0 {
		return refTbl.PrimaryKeys[0]
	}
	return colName
}
