package sqlparser

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/brunodabo/analysesi/internal/model"
)

// parsedColumn holds a column extracted from a CREATE TABLE statement.
type parsedColumn struct {
	Name       string
	Type       string
	Size       int
	NotNull    bool
	PrimaryKey bool
	AutoInc    bool
}

// parsedFK holds a foreign key extracted from a CREATE TABLE.
type parsedFK struct {
	Column    string
	RefTable  string
	RefColumn string
	NotNull   bool
}

// ParsedTable holds one table extracted from SQL DDL.
type ParsedTable struct {
	Name    string
	Columns []parsedColumn
	PKs     []string // composite PK columns
	FKs     []parsedFK
}

// regex patterns for SQL DDL parsing
var (
	reCreateTable = regexp.MustCompile(`(?is)\s*CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?(?:` + "`" + `)?(\w+)(?:` + "`" + `)?\s*\(`)

	reTableEnd = regexp.MustCompile(`\)\s*[^;]*;`)

	reColumnDef = regexp.MustCompile(`(?is)^\s*(?:` + "`" + `)?(\w+)(?:` + "`" + `)?\s+(INT(?:EGER)?|BIGINT|SMALLINT|TINYINT|VARCHAR|CHAR|TEXT|DATE|DATETIME|TIMESTAMP|FLOAT|DOUBLE|DECIMAL|NUMERIC|BOOLEAN|BOOL|BLOB|SERIAL|BIGSERIAL|ENUM|SET)(?:\((\d+)(?:\s*,\s*\d+)?\))?\s*(.*)$`)

	rePrimaryKey = regexp.MustCompile(`(?i)PRIMARY\s+KEY\s*\(([^)]+)\)`)

	reForeignKey = regexp.MustCompile(`(?i)FOREIGN\s+KEY\s*\(([^)]+)\)\s*REFERENCES\s+(?:` + "`" + `)?(\w+)(?:` + "`" + `)?\s*\(([^)]+)\)`)

	reSkipLine  = regexp.MustCompile(`(?i)^\s*(?:PRIMARY\s+KEY|FOREIGN\s+KEY|CONSTRAINT|INDEX|UNIQUE|KEY|CHECK|UNIQUE\s+KEY|USING)`)
	reNotNull   = regexp.MustCompile(`(?i)NOT\s+NULL`)
	reAutoInc   = regexp.MustCompile(`(?i)AUTO_INCREMENT|AUTOINCREMENT|GENERATED\s+BY\s+DEFAULT`)
	reInlinePK  = regexp.MustCompile(`(?i)PRIMARY\s+KEY`)
	reSerial    = regexp.MustCompile(`(?i)^(SERIAL|BIGSERIAL)$`)
	reDropTable = regexp.MustCompile(`(?i)^\s*DROP\s+TABLE`)
)

// splitTopLevel splits by comma but only at the top level (not inside parentheses).
func splitTopLevel(s string) []string {
	var parts []string
	depth := 0
	start := 0
	for i, c := range s {
		switch c {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	if start < len(s) {
		parts = append(parts, s[start:])
	}
	return parts
}

// ParseSQL parses a SQL DDL script and returns the parsed tables.
func ParseSQL(input string) ([]ParsedTable, error) {
	// Remove comment lines and DROP TABLE statements
	lines := strings.Split(input, "\n")
	var cleanLines []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "--") || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if reDropTable.MatchString(trimmed) {
			continue
		}
		cleanLines = append(cleanLines, line)
	}
	cleanInput := strings.Join(cleanLines, "\n")

	// Find all CREATE TABLE blocks
	var tables []ParsedTable

	// Manual parsing: find CREATE TABLE, then count parens to get the body
	for {
		loc := reCreateTable.FindStringSubmatchIndex(cleanInput)
		if loc == nil {
			break
		}
		tableName := strings.ToLower(cleanInput[loc[2]:loc[3]])

		// The body starts after the first '('
		bodyStart := loc[1] - 1 // position of the '(' after CREATE TABLE name
		if bodyStart < 0 || bodyStart >= len(cleanInput) || cleanInput[bodyStart] != '(' {
			break
		}

		// Count parentheses to find the matching ')'
		depth := 1
		i := bodyStart + 1
		for i < len(cleanInput) && depth > 0 {
			switch cleanInput[i] {
			case '(':
				depth++
			case ')':
				depth--
			}
			i++
		}
		if depth != 0 {
			break // malformed
		}
		body := cleanInput[bodyStart+1 : i-1]

		// Move past this table definition
		endLoc := reTableEnd.FindStringIndex(cleanInput[i-1:])
		if endLoc != nil {
			cleanInput = cleanInput[i-1+endLoc[1]:]
		} else {
			cleanInput = cleanInput[i:]
		}

		tbl := ParsedTable{Name: tableName}

		// Extract inline PRIMARY KEY clause
		pkMatch := rePrimaryKey.FindStringSubmatch(body)
		if pkMatch != nil {
			pkCols := strings.Split(pkMatch[1], ",")
			for _, c := range pkCols {
				tbl.PKs = append(tbl.PKs, strings.TrimSpace(c))
			}
		}

		// Extract FOREIGN KEY constraints
		fkMatches := reForeignKey.FindAllStringSubmatch(body, -1)
		for _, fk := range fkMatches {
			fkCol := strings.TrimSpace(fk[1])
			refTable := strings.ToLower(strings.TrimSpace(fk[2]))
			refCol := strings.TrimSpace(fk[3])
			tbl.FKs = append(tbl.FKs, parsedFK{
				Column:    fkCol,
				RefTable:  refTable,
				RefColumn: refCol,
			})
		}

		// Extract columns using top-level split + regex
		parts := splitTopLevel(body)
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" || reSkipLine.MatchString(part) {
				continue
			}

			cm := reColumnDef.FindStringSubmatch(part)
			if cm == nil {
				continue
			}

			colName := strings.TrimSpace(cm[1])
			colType := strings.ToUpper(strings.TrimSpace(cm[2]))
			colSize := 0
			if cm[3] != "" {
				fmt.Sscanf(cm[3], "%d", &colSize)
			}
			constraints := strings.ToUpper(cm[4])

			col := parsedColumn{
				Name: colName,
				Type: colType,
				Size: colSize,
			}

			// Normalize type
			if reSerial.MatchString(colType) {
				col.AutoInc = true
			}

			// Check constraints
			if reNotNull.MatchString(constraints) {
				col.NotNull = true
			}
			if reAutoInc.MatchString(constraints) {
				col.AutoInc = true
			}
			if reInlinePK.MatchString(constraints) {
				col.PrimaryKey = true
			}

			// Check if this column is in the primary key list
			for _, pk := range tbl.PKs {
				if pk == colName {
					col.PrimaryKey = true
					col.NotNull = true
					break
				}
			}

			tbl.Columns = append(tbl.Columns, col)
		}

		// Link each declared FK to the nullability of its column.
		for i := range tbl.FKs {
			for _, c := range tbl.Columns {
				if strings.EqualFold(c.Name, tbl.FKs[i].Column) {
					tbl.FKs[i].NotNull = c.NotNull
					break
				}
			}
		}

		tables = append(tables, tbl)
	}

	if len(tables) == 0 {
		return nil, fmt.Errorf("no CREATE TABLE statements found")
	}

	return tables, nil
}

// TablesToMCD converts parsed SQL tables into an MCD model.
// Each table becomes an entity, columns become attributes.
// Foreign keys become associations (declared FKs only).
func TablesToMCD(tables []ParsedTable) *model.MCDModel {
	return tablesToMCD(tables, false)
}

// TablesToMCDWithHeuristics is like TablesToMCD but also detects
// implicit foreign keys by naming convention ({table}_id, {table}_{pk}).
func TablesToMCDWithHeuristics(tables []ParsedTable) *model.MCDModel {
	return tablesToMCD(tables, true)
}

func tablesToMCD(tables []ParsedTable, withHeuristics bool) *model.MCDModel {
	mcd := model.NewMCDModel()

	// Phase 1: Create entities
	for _, t := range tables {
		ent := model.NewEntity(strings.ToUpper(t.Name), 0, 0)

		for _, c := range t.Columns {
			sqlType := c.Type
			if c.AutoInc {
				sqlType = "INT"
			}
			attr := model.Attribute{
				Code:         c.Name,
				Name:         c.Name,
				Type:         sqlType,
				Size:         c.Size,
				IsIdentifier: c.PrimaryKey,
			}
			ent.AddAttribute(attr)
			_ = mcd.AddToDictionary(attr)
		}
		_ = mcd.AddEntity(ent)
	}

	// Phase 2: Create associations from declared FKs
	for _, t := range tables {
		createAssociationsForFKs(mcd, t.Name, t.FKs)
	}

	// Phase 3: Optional heuristic detection
	if withHeuristics {
		for _, t := range tables {
			implicitFKs := detectImplicitFKs(t, tables)
			if len(implicitFKs) > 0 {
				createAssociationsForFKs(mcd, t.Name, implicitFKs)
			}
		}
	}

	return mcd
}

func createAssociationsForFKs(mcd *model.MCDModel, srcTable string, fks []parsedFK) {
	fkGroups := make(map[string][]parsedFK)
	for _, fk := range fks {
		fkGroups[fk.RefTable] = append(fkGroups[fk.RefTable], fk)
	}

	for refTable := range fkGroups {
		srcEntity := mcd.GetEntity(strings.ToUpper(srcTable))
		if srcEntity == nil || mcd.GetEntity(strings.ToUpper(refTable)) == nil {
			continue
		}
		// Mark the FK column(s) kept in the entity attributes by the reverse
		// engineering, so the transformer can reuse them instead of adding a
		// duplicate column when generating the MPD again.
		for _, fk := range fkGroups[refTable] {
			for i := range srcEntity.Attributes {
				if strings.EqualFold(srcEntity.Attributes[i].Code, fk.Column) {
					srcEntity.Attributes[i].IsForeignKey = true
				}
			}
		}
		// Avoid duplicate associations
		assocName := fmt.Sprintf("fk_%s_%s", srcTable, refTable)
		if existing := mcd.GetAssociation(assocName); existing != nil {
			continue
		}

		// Merise: the table that holds the foreign key is the "1" side
		// (COMMANDE (1,1) — passer — CLIENT (0,N)); the referenced table is the
		// "N" side. The min cardinality of the FK side follows the FK column's
		// NOT NULL constraint.
		notNull := true
		for _, fk := range fkGroups[refTable] {
			if !fk.NotNull {
				notNull = false
				break
			}
		}
		srcMin := "0"
		if notNull {
			srcMin = "1"
		}

		assoc := model.NewAssociation(assocName, 0, 0)
		_ = mcd.AddAssociation(assoc)
		_ = mcd.AddLink(model.NewLink(strings.ToUpper(srcTable), assocName, srcMin, "1"))
		_ = mcd.AddLink(model.NewLink(strings.ToUpper(refTable), assocName, "0", "N"))
	}
}

// detectImplicitFKs finds potential foreign keys by naming convention.
// Patterns: column "{table}_id" or "{table}_{pk}" where {table} exists.
func detectImplicitFKs(t ParsedTable, allTables []ParsedTable) []parsedFK {
	// Build a set of existing table names for quick lookup
	tableNames := make(map[string]bool)
	for _, tbl := range allTables {
		tableNames[strings.ToLower(tbl.Name)] = true
	}

	// Collect primary key columns for each table
	tablePKs := make(map[string][]string)
	for _, tbl := range allTables {
		var pks []string
		for _, c := range tbl.Columns {
			if c.PrimaryKey {
				pks = append(pks, strings.ToLower(c.Name))
			}
		}
		tablePKs[strings.ToLower(tbl.Name)] = pks
	}

	var detected []parsedFK
	seen := make(map[string]bool) // avoid duplicates

	for _, col := range t.Columns {
		colLower := strings.ToLower(col.Name)

		// Skip primary key columns
		if col.PrimaryKey {
			continue
		}

		// Pattern: {table}_id → references {table}.id
		// e.g., client_id → CLIENT(id)
		if strings.HasSuffix(colLower, "_id") {
			potentialTable := strings.TrimSuffix(colLower, "_id")
			if tableNames[potentialTable] && !seen[colLower] {
				refPK := "id"
				if pks, ok := tablePKs[potentialTable]; ok && len(pks) > 0 {
					refPK = pks[0]
				}
				detected = append(detected, parsedFK{Column: col.Name, RefTable: potentialTable, RefColumn: refPK, NotNull: col.NotNull})
				seen[colLower] = true
				continue
			}
		}

		// Pattern: id_{table} → references {table}(id_{table})
		// e.g., id_client → CLIENT(id_client)
		if strings.HasPrefix(colLower, "id_") && !seen[colLower] {
			potentialTable := strings.TrimPrefix(colLower, "id_")
			if potentialTable != strings.ToLower(t.Name) && tableNames[potentialTable] {
				refCol := colLower
				if pks, ok := tablePKs[potentialTable]; ok && len(pks) > 0 {
					refCol = pks[0]
					for _, pk := range pks {
						if pk == colLower {
							refCol = pk
							break
						}
					}
				}
				detected = append(detected, parsedFK{Column: col.Name, RefTable: potentialTable, RefColumn: refCol, NotNull: col.NotNull})
				seen[colLower] = true
				continue
			}
		}

		// Pattern: {table}_{pk} → references {table}({pk})
		// e.g., transfer_id_type_transfert → TYPE_TRANSFERT(id)
		for _, tbl := range allTables {
			tblLower := strings.ToLower(tbl.Name)
			if tblLower == strings.ToLower(t.Name) {
				continue // skip self-reference for heuristic
			}
			if pks, ok := tablePKs[tblLower]; ok && len(pks) > 0 {
				for _, pk := range pks {
					// Check if column starts with {table}_{pk}
					prefix := tblLower + "_" + pk
					if strings.HasPrefix(colLower, prefix) && !seen[colLower] {
						detected = append(detected, parsedFK{Column: col.Name, RefTable: tblLower, RefColumn: pk, NotNull: col.NotNull})
						seen[colLower] = true
						break
					}
					// Also check if column ends with _{table} (less common)
					suffix := "_" + tblLower
					if strings.HasSuffix(colLower, suffix) && !seen[colLower] {
						// Check if the prefix part looks like another table or is generic
						// Only apply if the column also contains an _id pattern
						if strings.Contains(colLower, "_id_") || strings.Count(colLower, "_") >= 2 {
							detected = append(detected, parsedFK{Column: col.Name, RefTable: tblLower, RefColumn: pk, NotNull: col.NotNull})
							seen[colLower] = true
							break
						}
					}
				}
			}
		}
	}

	return detected
}
