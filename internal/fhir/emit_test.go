package fhir

import (
	"encoding/json"
	"testing"
)

func TestNewOrganization(t *testing.T) {
	org := NewOrganization(
		"ut-ugrc-000123", "Example Care Center",
		"123 Main St", "Springdale", "UT", "84767",
		[]string{"nursing_home", "assisted_living", "not_a_type"}, // last is unknown → dropped
		"utah-ugrc-facilities", "Data courtesy of UGRC, CC BY 4.0.",
	)

	if org.ResourceType != "Organization" {
		t.Errorf("resourceType = %q", org.ResourceType)
	}
	if len(org.Address) != 1 || org.Address[0].Line[0] != "123 Main St" || org.Address[0].PostalCode != "84767" {
		t.Errorf("address mismatch: %+v", org.Address)
	}

	// Count extension kinds.
	var typeExts, sourceExts, attrExts int
	for _, e := range org.Extension {
		switch e.URL {
		case ExtensionInstitutionType:
			typeExts++
			if e.ValueCoding == nil || e.ValueCoding.System != CodeSystemInstitutionType {
				t.Errorf("type extension missing our code system: %+v", e)
			}
		case ExtensionSource:
			sourceExts++
			if e.ValueString != "utah-ugrc-facilities" {
				t.Errorf("source extension = %q", e.ValueString)
			}
		case ExtensionAttribution:
			attrExts++
		}
	}
	if typeExts != 2 {
		t.Errorf("type extensions = %d, want 2 (unknown code dropped)", typeExts)
	}
	if sourceExts != 1 {
		t.Errorf("source extensions = %d, want 1", sourceExts)
	}
	if attrExts != 1 {
		t.Errorf("attribution extensions = %d, want 1", attrExts)
	}

	// Round-trips through the parser Function 2 uses.
	b, err := json.Marshal(org)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := Parse(b, ModeOurs)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Types.String() != "assisted_living,nursing_home" {
		t.Errorf("round-trip types = %q", rec.Types.String())
	}
}

func TestNewOrganizationNoAttribution(t *testing.T) {
	org := NewOrganization("x-1", "", "1 Main St", "X", "UT", "84000",
		[]string{"hospital"}, "x-source", "") // empty credit → no attribution extension
	for _, e := range org.Extension {
		if e.URL == ExtensionAttribution {
			t.Error("attribution extension emitted with empty credit")
		}
	}
}
