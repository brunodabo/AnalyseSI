package transformer

import (
	"fmt"
	"strings"

	"github.com/brunodabo/analysesi/internal/model"
)

// normalizeType maps legacy/special types to standard SQL types.
func normalizeType(t string) string {
	switch strings.ToUpper(t) {
	case "AUTO_INCREMENT", "INT_AUTO_INCREMENT":
		return "INT"
	case "BIGINT_AUTO_INCREMENT":
		return "BIGINT"
	default:
		return strings.ToUpper(t)
	}
}

// Determine association type based on cardinalities and attributes.
func associationType(assoc *model.Association, mcd *model.MCDModel) string {
	links := mcd.GetLinksForAssociation(assoc.Name)

	if len(links) > 2 || len(assoc.Attributes) > 0 {
		return "PORTEUSE"
	}

	porteuse := true
	unUn := true
	zeroN := false
	zeroUn := false

	for _, l := range links {
		if l.CardMax != "N" {
			porteuse = false
		}
		if l.CardMax != "1" {
			unUn = false
		}
		if l.CardMin == "0" {
			if l.CardMax != "1" {
				zeroN = true
			} else {
				zeroUn = true
			}
		}
	}

	switch {
	case porteuse:
		return "PORTEUSE"
	case zeroUn:
		return "ZERO_UN"
	case unUn:
		return "UN_UN"
	case zeroN:
		return "ZERO_N"
	default:
		return "UN_N"
	}
}

// columnExists checks if a table already has a column with the given name.
func columnExists(tbl *model.Table, name string) bool {
	for _, c := range tbl.Columns {
		if c.Name == name {
			return true
		}
	}
	return false
}

// TransformMCDToMPD converts a conceptual data model (MCD) to a physical data model (MPD).
func TransformMCDToMPD(mcd *model.MCDModel) (*model.MPDModel, error) {
	mpd := model.NewMPDModel()

	// Phase 1: Create tables from entities
	for _, entity := range mcd.Entities {
		tbl := model.NewTable(strings.ToLower(entity.Name))
		tbl.X = entity.X
		tbl.Y = entity.Y

		for _, attr := range entity.Attributes {
			col := model.Column{
				Name:       attr.Code,
				Type:       normalizeType(attr.Type),
				Size:       attr.Size,
				PrimaryKey: attr.IsIdentifier,
				NotNull:    attr.IsIdentifier,
			}
			tbl.AddColumn(col)
		}

		if err := mpd.AddTable(tbl); err != nil {
			return nil, fmt.Errorf("adding table %s: %w", tbl.Name, err)
		}
	}

	// Phase 2: Process associations
	for _, assoc := range mcd.Associations {
		assocType := associationType(assoc, mcd)
		links := mcd.GetLinksForAssociation(assoc.Name)

		switch assocType {

		case "PORTEUSE":
			tableName := strings.ToLower(assoc.Name)

			// If a table with this name already exists (entity with same name),
			// add columns and FKs to it instead of creating a duplicate
			tbl := mpd.GetTable(tableName)
			if tbl == nil {
				tbl = model.NewTable(tableName)
				tbl.X = assoc.X
				tbl.Y = assoc.Y
			}

			for _, l := range links {
				entity := mcd.GetEntity(l.EntityName)
				if entity == nil || len(entity.Attributes) == 0 {
					continue
				}
				pkAttr := entity.Attributes[0]
				colName := pkAttr.Code

				// Skip if column already exists (collision with entity table)
				if !columnExists(tbl, colName) {
					tbl.AddColumn(model.Column{
						Name:       colName,
						Type:       normalizeType(pkAttr.Type),
						PrimaryKey: true,
						NotNull:    true,
					})
				}
				tbl.AddForeignKey(colName, strings.ToLower(entity.Name))
			}

			for _, attr := range assoc.Attributes {
				tbl.AddColumn(model.Column{
					Name: attr.Code,
					Type: normalizeType(attr.Type),
					Size: attr.Size,
				})
			}

			// Only add the table if it's new
			if mpd.GetTable(tableName) == nil {
				if err := mpd.AddTable(tbl); err != nil {
					return nil, fmt.Errorf("adding porteuse table %s: %w", tbl.Name, err)
				}
			}

		case "UN_UN", "ZERO_UN":
			if len(links) >= 2 {
				targetEntity := mcd.GetEntity(links[0].EntityName)
				sourceEntity := mcd.GetEntity(links[1].EntityName)
				if targetEntity == nil || sourceEntity == nil || len(targetEntity.Attributes) == 0 {
					continue
				}

				tbl := mpd.GetTable(strings.ToLower(sourceEntity.Name))
				if tbl == nil {
					continue
				}
				pkAttr := targetEntity.Attributes[0]
				targetName := strings.ToLower(targetEntity.Name)
				pkCode := pkAttr.Code

				// Déduplication : la première association garde le nom par défaut,
				// les suivantes portent le suffixe du nom de l'association
				fkColName := targetName + "_" + pkCode
				if columnExists(tbl, fkColName) {
					fkColName = fkColName + "_" + strings.ToLower(assoc.Name)
				}

				notNull := assocType == "UN_UN" && links[1].CardMin == "1"
				tbl.AddColumn(model.Column{
					Name:    fkColName,
					Type:    normalizeType(pkAttr.Type),
					NotNull: notNull,
				})
				tbl.AddForeignKey(fkColName, targetName)
			}

		case "UN_N", "ZERO_N":
			var nEntity *model.Entity
			var oneEntity *model.Entity
			for _, l := range links {
				entity := mcd.GetEntity(l.EntityName)
				if entity == nil {
					continue
				}
				if l.CardMax == "N" {
					nEntity = entity
				} else {
					oneEntity = entity
				}
			}

			if nEntity != nil && oneEntity != nil && len(nEntity.Attributes) > 0 {
				tbl := mpd.GetTable(strings.ToLower(oneEntity.Name))
				if tbl == nil {
					continue
				}
				pkAttr := nEntity.Attributes[0]
				nName := strings.ToLower(nEntity.Name)
				pkCode := pkAttr.Code

				// Déduplication : la première association garde le nom simple de la PK,
				// les suivantes portent le suffixe du nom de l'association
				// (ex. id_e1, id_e1_a2, id_e1_a3 — conforme à la sortie de l'outil d'origine)
				fkColName := pkCode
				if columnExists(tbl, fkColName) {
					fkColName = pkCode + "_" + strings.ToLower(assoc.Name)
				}

				notNull := assocType != "ZERO_N"
				tbl.AddColumn(model.Column{
					Name:    fkColName,
					Type:    normalizeType(pkAttr.Type),
					NotNull: notNull,
				})
				// La FK référence la colonne du même nom dans la table référencée :
				// lorsque le nom est dédupliqué (id_e1_a2, id_e1_a3…), la colonne
				// correspondante est aussi ajoutée à la table de l'entité côté N,
				// avec une contrainte UNIQUE (requise pour référencer une colonne
				// qui n'est pas la clé primaire).
				nTbl := mpd.GetTable(nName)
				if nTbl != nil && fkColName != pkCode && !columnExists(nTbl, fkColName) {
					nTbl.AddColumn(model.Column{
						Name:    fkColName,
						Type:    normalizeType(pkAttr.Type),
						NotNull: notNull,
						Unique:  true,
					})
				}
				tbl.AddForeignKey(fkColName, nName)
			}
		}
	}

	return mpd, nil
}
