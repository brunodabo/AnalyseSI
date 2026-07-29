package sqlgen

import (
	"fmt"
	"strings"

	"github.com/brunodabo/analysesi/internal/model"
)

type OracleGen struct{}

func (OracleGen) Name() string { return SyntaxOracle }

func (OracleGen) TypesWithoutSize() map[string]bool {
	return map[string]bool{
		"DATE": true, "BLOB": true, "CLOB": true, "NCLOB": true,
		"BOOLEAN": true, "BFILE": true, "LONG": true,
		"TIMESTAMP": true, "XMLTYPE": true,
	}
}

func (OracleGen) CreateTable(tbl *model.Table, mpd *model.MPDModel) string {
	noSize := OracleGen{}.TypesWithoutSize()
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("CREATE TABLE %s (", tbl.Name))
	first := true

	for _, col := range tbl.Columns {
		if !first {
			sb.WriteString(",")
		}
		first = false

		colDef := fmt.Sprintf("\n%s %s", col.Name, col.Type)
		if col.Size > 0 && !noSize[col.Type] {
			colDef = fmt.Sprintf("\n%s %s(%d)", col.Name, col.Type, col.Size)
		}
		if col.NotNull {
			colDef += " NOT NULL"
		}
		if col.Unique {
			colDef += " UNIQUE"
		}
		sb.WriteString(colDef)
	}

	if len(tbl.PrimaryKeys) > 0 {
		sb.WriteString(fmt.Sprintf(",\nPRIMARY KEY (%s)", strings.Join(tbl.PrimaryKeys, ", ")))
	}
	sb.WriteString(" );\n")
	return sb.String()
}

func (OracleGen) DropTable(tbl *model.Table) string {
	return fmt.Sprintf("DECLARE \n  existe_%s INTEGER ;\nBEGIN \n  SELECT count(*) INTO existe_%s FROM user_tables WHERE table_name = upper('%s') ;\n  IF existe_%s > 0 THEN \n    EXECUTE IMMEDIATE 'DROP TABLE %s CASCADE CONSTRAINTS' ;\n  END IF ;\nEND ;",
		tbl.Name, tbl.Name, tbl.Name, tbl.Name, tbl.Name)
}

func (OracleGen) ForeignKeys(tbl *model.Table, mpd *model.MPDModel) string {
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
