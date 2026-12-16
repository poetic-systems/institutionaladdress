package fhir

import (
	"testing"

	"github.com/poetic-systems/institutionaladdress"
)

func TestParseOurs(t *testing.T) {
	line := []byte(`{
		"resourceType": "Organization",
		"id": "ut-ugrc-000123",
		"name": "Example Care Center",
		"address": [{"line": ["123 Main St"], "city": "Springdale", "state": "UT", "postalCode": "84767"}],
		"extension": [
			{"url": "https://poetic.systems/fhir/StructureDefinition/institution-type",
			 "valueCoding": {"system": "https://poetic.systems/fhir/CodeSystem/institution-type", "code": "nursing_home"}},
			{"url": "https://poetic.systems/fhir/StructureDefinition/institution-type",
			 "valueCoding": {"system": "https://poetic.systems/fhir/CodeSystem/institution-type", "code": "assisted_living"}}
		]
	}`)
	rec, err := Parse(line, ModeOurs)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Line != "123 Main St" || rec.City != "Springdale" || rec.State != "UT" || rec.Zip != "84767" {
		t.Errorf("address mismatch: %+v", rec)
	}
	want := institutionaladdress.TypeNursingHome | institutionaladdress.TypeAssistedLiving
	if rec.Types != want {
		t.Errorf("types = %v, want %v", rec.Types, want)
	}
}

func TestParseOursUnknownCodeIgnored(t *testing.T) {
	line := []byte(`{
		"resourceType": "Organization",
		"address": [{"line": ["1 Main St"], "city": "X", "state": "UT", "postalCode": "84000"}],
		"extension": [
			{"url": "https://poetic.systems/fhir/StructureDefinition/institution-type",
			 "valueCoding": {"system": "https://poetic.systems/fhir/CodeSystem/institution-type", "code": "not_a_type"}}
		]
	}`)
	rec, err := Parse(line, ModeOurs)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Types != 0 {
		t.Errorf("unknown code should be ignored (§5.3), got %v", rec.Types)
	}
}

func TestParseBWell(t *testing.T) {
	line := []byte(`{
		"resourceType": "Organization",
		"address": [{"line": ["456 Oak Ave"], "city": "Denver", "state": "CO", "postalCode": "80202"}],
		"type": [{"coding": [{"system": "https://example.com/icanbwell/fhir/CodeSystem/institution-type", "code": "homeless_shelter"}]}],
		"extension": [{"url": "https://example.com/icanbwell/fhir/StructureDefinition/match-policy", "valueCode": "review"}]
	}`)
	rec, err := Parse(line, ModeBWell)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Types != institutionaladdress.TypeShelter {
		t.Errorf("homeless_shelter should map to shelter (§5.5), got %v", rec.Types)
	}
}

func TestParseBWellUnknownMapsToOther(t *testing.T) {
	line := []byte(`{
		"resourceType": "Organization",
		"address": [{"line": ["1 X St"], "city": "Y", "state": "Z", "postalCode": "00000"}],
		"type": [{"coding": [{"system": "https://example.com/icanbwell/fhir/CodeSystem/institution-type", "code": "mystery_facility"}]}]
	}`)
	rec, err := Parse(line, ModeBWell)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Types != institutionaladdress.TypeOther {
		t.Errorf("unknown b.well code should map to other (§5.5), got %v", rec.Types)
	}
}

func TestParseNoAddress(t *testing.T) {
	line := []byte(`{"resourceType": "Organization", "id": "x"}`)
	if _, err := Parse(line, ModeOurs); err == nil {
		t.Fatal("expected error for missing address")
	}
}
