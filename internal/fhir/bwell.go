package fhir

import "github.com/poetic-systems/institutionaladdress"

// bwellCodeToType maps b.well institution_type codes to our type bits
// (docs/SPEC.md §5.5). Note the name difference: b.well's homeless_shelter is our
// shelter. Codes not listed here map to TypeOther.
var bwellCodeToType = map[string]institutionaladdress.Type{
	"assisted_living":         institutionaladdress.TypeAssistedLiving,
	"nursing_home":            institutionaladdress.TypeNursingHome,
	"hospital":                institutionaladdress.TypeHospital,
	"homeless_shelter":        institutionaladdress.TypeShelter,
	"correctional":            institutionaladdress.TypeCorrectional,
	"halfway_house":           institutionaladdress.TypeHalfwayHouse,
	"psychiatric_hospital":    institutionaladdress.TypePsychiatricHospital,
	"federal_correctional":    institutionaladdress.TypeFederalCorrectional,
	"long_term_hospital":      institutionaladdress.TypeLongTermHospital,
	"senior_living":           institutionaladdress.TypeSeniorLiving,
	"hospice":                 institutionaladdress.TypeHospice,
	"higher_education_campus": institutionaladdress.TypeHigherEducation,
}

// bwellParseType maps a b.well institution_type code to our type bit. Unknown
// codes map to TypeOther (§5.5), unlike our own namespace where unknown codes are
// ignored (§5.3).
func bwellParseType(code string) institutionaladdress.Type {
	if t, ok := bwellCodeToType[code]; ok {
		return t
	}
	return institutionaladdress.TypeOther
}
