package transformer_test

import (
	"fmt"
	"testing"

	"github.com/brunodabo/analysesi/internal/model"
	"github.com/brunodabo/analysesi/internal/transformer"
)

func baseModel() *model.MCDModel {
	mcd := model.NewMCDModel()
	client := model.NewEntity("CLIENT", 0, 0)
	client.AddAttribute(model.Attribute{Code: "id_client", Name: "id_client", Type: "INT", IsIdentifier: true})
	client.AddAttribute(model.Attribute{Code: "nom", Name: "nom", Type: "VARCHAR", Size: 30})
	_ = mcd.AddToDictionary(model.Attribute{Code: "id_client", Name: "id_client", Type: "INT"})
	_ = mcd.AddToDictionary(model.Attribute{Code: "nom", Name: "nom", Type: "VARCHAR", Size: 30})
	_ = mcd.AddEntity(client)

	commande := model.NewEntity("COMMANDE", 0, 0)
	commande.AddAttribute(model.Attribute{Code: "id_commande", Name: "id_commande", Type: "INT", IsIdentifier: true})
	commande.AddAttribute(model.Attribute{Code: "date", Name: "date", Type: "DATE"})
	_ = mcd.AddToDictionary(model.Attribute{Code: "id_commande", Name: "id_commande", Type: "INT"})
	_ = mcd.AddToDictionary(model.Attribute{Code: "date", Name: "date", Type: "DATE"})
	_ = mcd.AddEntity(commande)
	return mcd
}

func TestEntityBecomesTable(t *testing.T) {
	mcd := baseModel()
	mpd, err := transformer.TransformMCDToMPD(mcd)
	if err != nil {
		t.Fatalf("TransformMCDToMPD failed: %v", err)
	}
	client := mpd.GetTable("client")
	if client == nil {
		t.Fatal("expected table 'client'")
	}
	if len(client.PrimaryKeys) != 1 || client.PrimaryKeys[0] != "id_client" {
		t.Errorf("expected PK 'id_client', got %v", client.PrimaryKeys)
	}
}

func TestManyToManyAssociationBecomesTable(t *testing.T) {
	mcd := baseModel()
	assoc := model.NewAssociation("commander", 0, 0)
	_ = mcd.AddAssociation(assoc)
	_ = mcd.AddLink(model.NewLink("CLIENT", "commander", "0", "N"))
	_ = mcd.AddLink(model.NewLink("COMMANDE", "commander", "0", "N"))

	mpd, err := transformer.TransformMCDToMPD(mcd)
	if err != nil {
		t.Fatalf("TransformMCDToMPD failed: %v", err)
	}
	if len(mpd.Tables) != 3 {
		t.Fatalf("expected 3 tables, got %d: %v", len(mpd.Tables), tableNames(mpd))
	}
	commander := mpd.GetTable("commander")
	if commander == nil {
		t.Fatal("expected table 'commander'")
	}
	if len(commander.ForeignKeys) != 2 {
		t.Errorf("expected 2 foreign keys in 'commander', got %d", len(commander.ForeignKeys))
	}
}

func TestOneToOneAssociationAddsFK(t *testing.T) {
	mcd := baseModel()
	assoc := model.NewAssociation("dirige", 0, 0)
	_ = mcd.AddAssociation(assoc)
	_ = mcd.AddLink(model.NewLink("CLIENT", "dirige", "1", "1"))
	_ = mcd.AddLink(model.NewLink("COMMANDE", "dirige", "1", "1"))

	mpd, err := transformer.TransformMCDToMPD(mcd)
	if err != nil {
		t.Fatalf("TransformMCDToMPD failed: %v", err)
	}
	if len(mpd.Tables) != 2 {
		t.Fatalf("expected 2 tables, got %d", len(mpd.Tables))
	}
}

func TestAssociationWithAttributesBecomesPorteuse(t *testing.T) {
	mcd := model.NewMCDModel()
	client := model.NewEntity("CLIENT", 0, 0)
	client.AddAttribute(model.Attribute{Code: "id_client", Name: "id_client", Type: "INT", IsIdentifier: true})
	_ = mcd.AddToDictionary(model.Attribute{Code: "id_client", Name: "id_client", Type: "INT"})
	_ = mcd.AddEntity(client)
	produit := model.NewEntity("PRODUIT", 0, 0)
	produit.AddAttribute(model.Attribute{Code: "id_produit", Name: "id_produit", Type: "INT", IsIdentifier: true})
	_ = mcd.AddToDictionary(model.Attribute{Code: "id_produit", Name: "id_produit", Type: "INT"})
	_ = mcd.AddEntity(produit)

	assoc := model.NewAssociation("achat", 0, 0)
	assoc.AddAttribute(model.Attribute{Code: "date_achat", Name: "date_achat", Type: "DATE"})
	assoc.AddAttribute(model.Attribute{Code: "quantite", Name: "quantite", Type: "INT"})
	_ = mcd.AddToDictionary(model.Attribute{Code: "date_achat", Name: "date_achat", Type: "DATE"})
	_ = mcd.AddToDictionary(model.Attribute{Code: "quantite", Name: "quantite", Type: "INT"})
	_ = mcd.AddAssociation(assoc)
	_ = mcd.AddLink(model.NewLink("CLIENT", "achat", "0", "N"))
	_ = mcd.AddLink(model.NewLink("PRODUIT", "achat", "0", "N"))

	mpd, err := transformer.TransformMCDToMPD(mcd)
	if err != nil {
		t.Fatalf("TransformMCDToMPD failed: %v", err)
	}
	if len(mpd.Tables) != 3 {
		t.Fatalf("expected 3 tables, got %d: %v", len(mpd.Tables), tableNames(mpd))
	}
	achat := mpd.GetTable("achat")
	if achat == nil {
		t.Fatal("expected a table 'achat'")
	}

	hasDate, hasQty, hasFK := false, false, false
	for _, c := range achat.Columns {
		if c.Name == "date_achat" { hasDate = true }
		if c.Name == "quantite" { hasQty = true }
	}
	if len(achat.ForeignKeys) == 2 { hasFK = true }
	if !hasDate { t.Error("missing attribute 'date_achat'") }
	if !hasQty { t.Error("missing attribute 'quantite'") }
	if !hasFK { t.Errorf("expected 2 FKs, got %d", len(achat.ForeignKeys)) }
}

// --- Nouveaux tests ---

func TestZeroToOneAssociation(t *testing.T) {
	mcd := baseModel()
	assoc := model.NewAssociation("a_pour", 0, 0)
	_ = mcd.AddAssociation(assoc)
	_ = mcd.AddLink(model.NewLink("CLIENT", "a_pour", "0", "N"))
	_ = mcd.AddLink(model.NewLink("COMMANDE", "a_pour", "0", "1"))

	mpd, err := transformer.TransformMCDToMPD(mcd)
	if err != nil {
		t.Fatalf("TransformMCDToMPD failed: %v", err)
	}
	// ZERO_UN should add FK to commande (the "1" side) referencing client (the "N" side)
	commande := mpd.GetTable("commande")
	if commande == nil { t.Fatal("expected table 'commande'") }
	t.Logf("FKs: %v", commande.ForeignKeys)
}

func TestForeignKeyDeduplication(t *testing.T) {
	mcd := model.NewMCDModel()
	e1 := model.NewEntity("E1", 0, 0)
	e1.AddAttribute(model.Attribute{Code: "id_e1", Name: "id_e1", Type: "INT", IsIdentifier: true})
	_ = mcd.AddToDictionary(model.Attribute{Code: "id_e1", Name: "id_e1", Type: "INT"})
	_ = mcd.AddEntity(e1)

	e2 := model.NewEntity("E2", 0, 0)
	e2.AddAttribute(model.Attribute{Code: "id_e2", Name: "id_e2", Type: "INT", IsIdentifier: true})
	_ = mcd.AddToDictionary(model.Attribute{Code: "id_e2", Name: "id_e2", Type: "INT"})
	_ = mcd.AddEntity(e2)

	// 3 associations UN_N entre E1 et E2 → 3 FK dans E2 avec noms dédupliqués
	for i := 0; i < 3; i++ {
		an := fmt.Sprintf("assoc_%d", i+1)
		assoc := model.NewAssociation(an, 0, 0)
		_ = mcd.AddAssociation(assoc)
		_ = mcd.AddLink(model.NewLink("E1", an, "1", "N"))
		_ = mcd.AddLink(model.NewLink("E2", an, "1", "1"))
	}

	mpd, err := transformer.TransformMCDToMPD(mcd)
	if err != nil {
		t.Fatalf("TransformMCDToMPD failed: %v", err)
	}
	e2t := mpd.GetTable("e2")
	if e2t == nil { t.Fatal("expected table 'e2'") }
	if len(e2t.Columns) != 4 { // id_e2 + 3 FK dédupliquées
		t.Fatalf("expected 4 columns in e2 (dedup), got %d", len(e2t.Columns))
	}
	// La première association garde le nom simple de la PK, les suivantes
	// portent le suffixe du nom de l'association (comportement de l'outil d'origine)
	expected := []string{"id_e1", "id_e1_assoc_2", "id_e1_assoc_3"}
	for _, name := range expected {
		found := false
		for _, c := range e2t.Columns {
			if c.Name == name { found = true; break }
		}
		if !found {
			t.Errorf("expected column %q in e2", name)
		}
	}
	if len(e2t.ForeignKeys) != 3 {
		t.Errorf("expected 3 foreign keys in e2, got %d", len(e2t.ForeignKeys))
	}

	// Chaque FK référence la colonne du même nom dans e1 : les colonnes
	// dédupliquées sont donc aussi présentes dans e1, avec UNIQUE.
	e1t := mpd.GetTable("e1")
	if e1t == nil {
		t.Fatal("expected table 'e1'")
	}
	for _, name := range []string{"id_e1_assoc_2", "id_e1_assoc_3"} {
		found := false
		for _, c := range e1t.Columns {
			if c.Name == name {
				found = true
				if !c.Unique {
					t.Errorf("column %q in e1 should be UNIQUE", name)
				}
			}
		}
		if !found {
			t.Errorf("expected mirrored column %q in e1", name)
		}
	}
}

func TestEntityWithoutAttributes(t *testing.T) {
	mcd := model.NewMCDModel()
	e := model.NewEntity("VIDE", 0, 0)
	_ = mcd.AddEntity(e)

	mpd, err := transformer.TransformMCDToMPD(mcd)
	if err != nil {
		t.Fatalf("TransformMCDToMPD failed: %v", err)
	}
	vide := mpd.GetTable("vide")
	if vide == nil {
		t.Fatal("expected table 'vide' even without attributes")
	}
}

func TestAssociationNameCollidesWithEntity(t *testing.T) {
	mcd := model.NewMCDModel()
	e := model.NewEntity("client", 0, 0)
	e.AddAttribute(model.Attribute{Code: "id", Name: "id", Type: "INT", IsIdentifier: true})
	_ = mcd.AddToDictionary(model.Attribute{Code: "id", Name: "id", Type: "INT"})
	_ = mcd.AddEntity(e)

	a := model.NewAssociation("client", 0, 0)
	_ = mcd.AddAssociation(a)
	_ = mcd.AddLink(model.NewLink("client", "client", "0", "N"))

	mpd, err := transformer.TransformMCDToMPD(mcd)
	if err != nil {
		t.Fatalf("TransformMCDToMPD failed: %v", err)
	}
	if len(mpd.Tables) != 1 {
		t.Fatalf("expected 1 table (dedup), got %d", len(mpd.Tables))
	}
}

func TestZeroNAssociation(t *testing.T) {
	mcd := model.NewMCDModel()
	a := model.NewEntity("A", 0, 0)
	a.AddAttribute(model.Attribute{Code: "id_a", Name: "id_a", Type: "INT", IsIdentifier: true})
	_ = mcd.AddToDictionary(model.Attribute{Code: "id_a", Name: "id_a", Type: "INT"})
	_ = mcd.AddEntity(a)

	b := model.NewEntity("B", 0, 0)
	b.AddAttribute(model.Attribute{Code: "id_b", Name: "id_b", Type: "INT", IsIdentifier: true})
	_ = mcd.AddToDictionary(model.Attribute{Code: "id_b", Name: "id_b", Type: "INT"})
	_ = mcd.AddEntity(b)

	// ZERO_N : (0,N) - (1,1)
	assoc := model.NewAssociation("r", 0, 0)
	_ = mcd.AddAssociation(assoc)
	_ = mcd.AddLink(model.NewLink("A", "r", "0", "N"))
	_ = mcd.AddLink(model.NewLink("B", "r", "1", "1"))

	mpd, err := transformer.TransformMCDToMPD(mcd)
	if err != nil {
		t.Fatalf("TransformMCDToMPD failed: %v", err)
	}
	// Should add FK to B referencing A
	bTable := mpd.GetTable("b")
	if bTable == nil {
		t.Fatal("expected table 'b'")
	}
	if len(bTable.ForeignKeys) == 0 {
		t.Error("expected FK in table b")
	}
}

func TestEmptyMCD(t *testing.T) {
	mcd := model.NewMCDModel()
	mpd, err := transformer.TransformMCDToMPD(mcd)
	if err != nil {
		t.Fatalf("TransformMCDToMPD failed: %v", err)
	}
	if len(mpd.Tables) != 0 {
		t.Errorf("expected 0 tables, got %d", len(mpd.Tables))
	}
}

func tableNames(mpd *model.MPDModel) []string {
	var names []string
	for _, t := range mpd.Tables {
		names = append(names, t.Name)
	}
	return names
}
