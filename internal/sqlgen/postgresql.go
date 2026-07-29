package sqlgen

import (
	"fmt"
	"strings"

	"github.com/brunodabo/analysesi/internal/model"
)

type PostgreSQLGen struct{}

func (PostgreSQLGen) Name() string { return SyntaxPostgreSQL }

func (PostgreSQLGen) TypesWithoutSize() map[string]bool {
	return map[string]bool{
		"BIT": true, "BOOL": true, "BOOLEAN": true, "BLOB": true,
		"DATE": true, "TEXT": true, "TIME": true, "TIMESTAMP": true,
		"JSON": true, "JSONB": true, "UUID": true,
		"SERIAL": true, "BIGSERIAL": true, "SMALLSERIAL": true,
	}
}

func (PostgreSQLGen) CreateTable(tbl *model.Table, mpd *model.MPDModel) string {
	noSize := PostgreSQLGen{}.TypesWithoutSize()
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("CREATE TABLE %s (", tbl.Name))
	first := true
	firstCol := true

	for _, col := range tbl.Columns {
		if !first {
			sb.WriteString(",")
		}
		first = false

		colType := col.Type

		if firstCol && col.PrimaryKey {
			if colType == "INT" {
				colType = "SERIAL"
			} else if colType == "BIGINT" {
				colType = "BIGSERIAL"
			}
		}
		if colType == "DATETIME" {
			colType = "TIMESTAMP"
		}

		colDef := fmt.Sprintf("\n%s %s", col.Name, colType)
		if col.Size > 0 && !noSize[col.Type] && colType != "SERIAL" && colType != "BIGSERIAL" {
			colDef = fmt.Sprintf("\n%s %s(%d)", col.Name, colType, col.Size)
		}
		if col.NotNull {
			colDef += " NOT NULL"
		}
		if col.Unique {
			colDef += " UNIQUE"
		}
		firstCol = false
		sb.WriteString(colDef)
	}

	if len(tbl.PrimaryKeys) > 0 {
		sb.WriteString(fmt.Sprintf(",\nPRIMARY KEY (%s)", strings.Join(tbl.PrimaryKeys, ", ")))
	}
	sb.WriteString(" );\n")
	return sb.String()
}

func (PostgreSQLGen) DropTable(tbl *model.Table) string {
	return fmt.Sprintf("DROP TABLE IF EXISTS %s ;", tbl.Name)
}

func (PostgreSQLGen) ForeignKeys(tbl *model.Table, mpd *model.MPDModel) string {
	if len(tbl.ForeignKeys) == 0 {
		return ""
	}
	var sb strings.Builder
	for colName, refTable := range tbl.ForeignKeys {
		rpk := refPK(mpd, refTable, colName)
		sb.WriteString(fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT FK_%s_%s FOREIGN KEY (%s) REFERENCES %s (%s);\n",
			tbl.Name, tbl.Name, colName, colName, refTable, rpk))
	}
	return sb.String()
}
