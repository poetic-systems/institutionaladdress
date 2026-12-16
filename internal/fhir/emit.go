package fhir

import "github.com/poetic-systems/institutionaladdress"

// EmitOrganization is the FHIR R4 Organization resource Function 1 emits (§5.1).
type EmitOrganization struct {
	ResourceType string          `json:"resourceType"`
	ID           string          `json:"id"`
	Name         string          `json:"name,omitempty"`
	Address      []EmitAddress   `json:"address"`
	Extension    []EmitExtension `json:"extension,omitempty"`
}

// EmitAddress is the address block of an emitted Organization.
type EmitAddress struct {
	Line       []string `json:"line"`
	City       string   `json:"city,omitempty"`
	State      string   `json:"state,omitempty"`
	PostalCode string   `json:"postalCode,omitempty"`
}

// EmitExtension is one FHIR extension. Only the field matching its URL is set.
type EmitExtension struct {
	URL         string      `json:"url"`
	ValueCoding *EmitCoding `json:"valueCoding,omitempty"`
	ValueString string      `json:"valueString,omitempty"`
}

// EmitCoding is a valueCoding payload.
type EmitCoding struct {
	System string `json:"system"`
	Code   string `json:"code"`
}

// NewOrganization builds an Organization resource for one institution from a
// source. typeCodes are canonical institution-type codes (§5.4); unrecognized
// codes are ignored (§5.3). It emits one institution-type extension per recognized
// code, an institution-source extension (valueString = sourceID), and — when
// credit is non-empty — an institution-attribution extension (§5.2). Attribution
// is carried whenever credit is set, regardless of tier (§3.2 rule 3).
func NewOrganization(id, name, line, city, state, zip string, typeCodes []string, sourceID, attributionCredit string) EmitOrganization {
	org := EmitOrganization{
		ResourceType: "Organization",
		ID:           id,
		Name:         name,
		Address: []EmitAddress{{
			Line:       []string{line},
			City:       city,
			State:      state,
			PostalCode: zip,
		}},
	}
	for _, code := range typeCodes {
		if institutionaladdress.ParseType(code) == 0 {
			continue // unknown code ignored (§5.3)
		}
		org.Extension = append(org.Extension, EmitExtension{
			URL:         ExtensionInstitutionType,
			ValueCoding: &EmitCoding{System: CodeSystemInstitutionType, Code: code},
		})
	}
	if sourceID != "" {
		org.Extension = append(org.Extension, EmitExtension{URL: ExtensionSource, ValueString: sourceID})
	}
	if attributionCredit != "" {
		org.Extension = append(org.Extension, EmitExtension{URL: ExtensionAttribution, ValueString: attributionCredit})
	}
	return org
}
