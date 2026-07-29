package parser_test

import (
	"bytes"
	"compress/gzip"
	"io"
	"testing"

	"github.com/brunodabo/analysesi/internal/parser"
)

// gzipASI compresses the given XML content into a reader mimicking a .asi file.
func gzipASI(t *testing.T, content string) io.Reader {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write([]byte(content)); err != nil {
		t.Fatalf("failed to gzip content: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("failed to close gzip writer: %v", err)
	}
	return &buf
}

func TestParseASIInvalidXML(t *testing.T) {
	_, err := parser.ParseASI(gzipASI(t, "ceci n'est pas du xml"))
	if err == nil {
		t.Error("expected error for invalid XML content")
	}
}

func TestParseASIDuplicateDictionaryEntry(t *testing.T) {
	content := `<analyse><module id="merise"><dictionnaire>` +
		`<information code="id_e" nom="id_e" type="INT" taille="0" utilise="false"/>` +
		`<information code="id_e" nom="id_e" type="INT" taille="0" utilise="false"/>` +
		`</dictionnaire><mcd></mcd></module></analyse>`
	_, err := parser.ParseASI(gzipASI(t, content))
	if err == nil {
		t.Error("expected error for duplicate dictionary entries")
	}
}

func TestParseASIDuplicateEntity(t *testing.T) {
	content := `<analyse><module id="merise"><dictionnaire>` +
		`<information code="id_e" nom="id_e" type="INT" taille="0" utilise="false"/>` +
		`</dictionnaire><mcd>` +
		`<entite nom="E" x="10" y="20"><information code="id_e"/></entite>` +
		`<entite nom="E" x="30" y="40"><information code="id_e"/></entite>` +
		`</mcd></module></analyse>`
	_, err := parser.ParseASI(gzipASI(t, content))
	if err == nil {
		t.Error("expected error for duplicate entity names")
	}
}

func TestParseASIDuplicateAssociation(t *testing.T) {
	content := `<analyse><module id="merise"><dictionnaire>` +
		`<information code="id_e" nom="id_e" type="INT" taille="0" utilise="false"/>` +
		`</dictionnaire><mcd>` +
		`<entite nom="E" x="10" y="20"><information code="id_e"/></entite>` +
		`<association nom="R" x="0" y="0"><information code="id_e"/></association>` +
		`<association nom="R" x="0" y="0"><information code="id_e"/></association>` +
		`</mcd></module></analyse>`
	_, err := parser.ParseASI(gzipASI(t, content))
	if err == nil {
		t.Error("expected error for duplicate association names")
	}
}

func TestParseASIInvalidTaille(t *testing.T) {
	content := `<analyse><module id="merise"><dictionnaire>` +
		`<information code="id_e" nom="id_e" type="INT" taille="abc" utilise="false"/>` +
		`</dictionnaire><mcd></mcd></module></analyse>`
	mcd, err := parser.ParseASI(gzipASI(t, content))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mcd.Dictionary) != 1 || mcd.Dictionary[0].Size != 0 {
		t.Errorf("expected entry with size 0 for invalid taille, got %+v", mcd.Dictionary)
	}
}

func TestParseASIUnknownDictionaryRef(t *testing.T) {
	// Entity references an attribute that is not in the dictionary
	content := `<analyse><module id="merise"><dictionnaire>` +
		`<information code="id_e" nom="id_e" type="INT" taille="0" utilise="false"/>` +
		`</dictionnaire><mcd>` +
		`<entite nom="E" x="10" y="20"><information code="code_inconnu"/></entite>` +
		`</mcd></module></analyse>`
	mcd, err := parser.ParseASI(gzipASI(t, content))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mcd.Entities) != 1 {
		t.Fatalf("expected 1 entity, got %d", len(mcd.Entities))
	}
	if len(mcd.Entities[0].Attributes) != 0 {
		t.Errorf("expected no attributes for unknown dictionary ref, got %d", len(mcd.Entities[0].Attributes))
	}
}

func TestParseASIOrphanedLinkSkipped(t *testing.T) {
	content := `<analyse><module id="merise"><dictionnaire>` +
		`<information code="id_e" nom="id_e" type="INT" taille="0" utilise="false"/>` +
		`</dictionnaire><mcd>` +
		`<entite nom="E" x="10" y="20"><information code="id_e"/></entite>` +
		`<association nom="R" x="0" y="0"></association>` +
		`<lien elem1="R" elem2="ENTITE_INEXISTANTE" cardmin="0" cardmax="N"/>` +
		`</mcd></module></analyse>`
	mcd, err := parser.ParseASI(gzipASI(t, content))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mcd.Links) != 0 {
		t.Errorf("expected orphaned link to be skipped, got %d links", len(mcd.Links))
	}
}
