package notice

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/poetic-systems/institutionaladdress/internal/fhir"
	"github.com/poetic-systems/institutionaladdress/internal/sources"
)

// row builds one of our NDJSON Organization lines for a source.
func row(t *testing.T, sourceID string) string {
	t.Helper()
	org := fhir.NewOrganization(sourceID+"-0", "Facility", "1 Main St", "Town", "CA", "90001",
		[]string{"nursing_home"}, sourceID, "")
	b, err := json.Marshal(org)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(b)
}

func TestOnlyContributingSourcesListed(t *testing.T) {
	f := &sources.File{Sources: []sources.Source{
		{ID: "alpha", Name: "Alpha Source"},
		{ID: "beta", Name: "Beta Source"},
		{ID: "gamma", Name: "Gamma Source (enabled but no collector ran)"},
	}}
	// NDJSON contains records from alpha and beta only — gamma contributed nothing.
	ndjson := row(t, "alpha") + "\n" + row(t, "beta") + "\n"
	got, err := Generate(strings.NewReader(ndjson), f)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if !strings.Contains(got, "Alpha Source (alpha)") {
		t.Errorf("NOTICE missing contributing alpha:\n%s", got)
	}
	if !strings.Contains(got, "Beta Source (beta)") {
		t.Errorf("NOTICE missing contributing beta:\n%s", got)
	}
	if strings.Contains(got, "gamma") || strings.Contains(got, "Gamma") {
		t.Errorf("NOTICE overclaims non-contributing gamma:\n%s", got)
	}
}

func TestAttributionCarried(t *testing.T) {
	f := &sources.File{Sources: []sources.Source{
		{ID: "alpha", Name: "Alpha Source", Attribution: sources.Attribution{
			Required:       true,
			Credit:         "Credit line for Alpha",
			Citation:       "Cite Alpha",
			LicenseTextRef: "licenses/ALPHA.txt",
		}},
	}}
	got, err := Generate(strings.NewReader(row(t, "alpha")+"\n"), f)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	for _, want := range []string{"Credit line for Alpha", "Cite Alpha", "licenses/ALPHA.txt", "Bundled license texts"} {
		if !strings.Contains(got, want) {
			t.Errorf("NOTICE missing %q:\n%s", want, got)
		}
	}
}

func TestConsumerSuppliedRecords(t *testing.T) {
	f := &sources.File{Sources: []sources.Source{{ID: "alpha", Name: "Alpha Source"}}}
	// A record with no institution-source extension (consumer-supplied / b.well).
	consumer := `{"resourceType":"Organization","address":[{"line":["1 Main St"],"city":"X","state":"CA","postalCode":"90001"}]}`
	ndjson := row(t, "alpha") + "\n" + consumer + "\n"
	got, err := Generate(strings.NewReader(ndjson), f)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if !strings.Contains(got, "consumer-supplied record(s)") {
		t.Errorf("NOTICE missing consumer-supplied note:\n%s", got)
	}
	if !strings.Contains(got, "Alpha Source (alpha)") {
		t.Errorf("NOTICE missing contributing alpha:\n%s", got)
	}
}

func TestUnknownContributingSource(t *testing.T) {
	f := &sources.File{Sources: []sources.Source{{ID: "alpha", Name: "Alpha Source"}}}
	// Provenance id not present in the canonical registry.
	got, err := Generate(strings.NewReader(row(t, "not-in-registry")+"\n"), f)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if !strings.Contains(got, "not in the canonical registry") {
		t.Errorf("NOTICE missing unknown-source section:\n%s", got)
	}
	if !strings.Contains(got, "not-in-registry") {
		t.Errorf("NOTICE missing unknown source id:\n%s", got)
	}
	if strings.Contains(got, "Alpha Source") {
		t.Errorf("NOTICE listed non-contributing alpha:\n%s", got)
	}
}
