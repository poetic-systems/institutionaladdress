package institutionaladdress

// Type is the institution-type bitset (docs/SPEC.md §5.4). Bits 0–12 are
// defined; bits 13–15 are reserved. Once data/institutions.bin ships, these bit
// assignments are ABI and must not change without a format version bump.
//
// The taxonomy preserves residential/office/mixed distinctions as facts, not
// policy labels: consumers map Types to their own matching policy.
type Type uint16

// The thirteen institution types (docs/SPEC.md §5.4).
const (
	TypeAssistedLiving      Type = 1 << 0  // assisted_living
	TypeNursingHome         Type = 1 << 1  // nursing_home
	TypeHospital            Type = 1 << 2  // hospital (acute care)
	TypePsychiatricHospital Type = 1 << 3  // psychiatric_hospital
	TypeLongTermHospital    Type = 1 << 4  // long_term_hospital
	TypeCorrectional        Type = 1 << 5  // state/local jail or prison
	TypeFederalCorrectional Type = 1 << 6  // federal correctional facility
	TypeShelter             Type = 1 << 7  // homeless shelter
	TypeHalfwayHouse        Type = 1 << 8  // halfway house
	TypeSeniorLiving        Type = 1 << 9  // independent/retirement, non-medical
	TypeHospice             Type = 1 << 10 // hospice
	TypeHigherEducation     Type = 1 << 11 // higher_education_campus
	TypeOther               Type = 1 << 12 // other institution (factual catch-all)
)

// codeToType maps each canonical institution-type code (§5.4) to its bit.
var codeToType = map[string]Type{
	"assisted_living":         TypeAssistedLiving,
	"nursing_home":            TypeNursingHome,
	"hospital":                TypeHospital,
	"psychiatric_hospital":    TypePsychiatricHospital,
	"long_term_hospital":      TypeLongTermHospital,
	"correctional":            TypeCorrectional,
	"federal_correctional":    TypeFederalCorrectional,
	"shelter":                 TypeShelter,
	"halfway_house":           TypeHalfwayHouse,
	"senior_living":           TypeSeniorLiving,
	"hospice":                 TypeHospice,
	"higher_education_campus": TypeHigherEducation,
	"other":                   TypeOther,
}

// typeToCode is the inverse of codeToType, for NOTICE and debug output.
var typeToCode = map[Type]string{
	TypeAssistedLiving:      "assisted_living",
	TypeNursingHome:         "nursing_home",
	TypeHospital:            "hospital",
	TypePsychiatricHospital: "psychiatric_hospital",
	TypeLongTermHospital:    "long_term_hospital",
	TypeCorrectional:        "correctional",
	TypeFederalCorrectional: "federal_correctional",
	TypeShelter:             "shelter",
	TypeHalfwayHouse:        "halfway_house",
	TypeSeniorLiving:        "senior_living",
	TypeHospice:             "hospice",
	TypeHigherEducation:     "higher_education_campus",
	TypeOther:               "other",
}

// ParseType maps an institution-type code from our code system (§5.4) to its
// bit. Unknown codes return 0 so the builder can skip them (docs/SPEC.md §5.3);
// callers that want a fallback should OR in TypeOther explicitly.
func ParseType(code string) Type {
	return codeToType[code]
}

// Code returns the canonical code for a single-bit Type, or "" if t is not
// exactly one defined bit.
func (t Type) Code() string {
	return typeToCode[t]
}

// String returns the canonical codes set in t, comma-separated in bit order.
// It returns "" for an empty bitset and "unknown" for bits outside §5.4.
func (t Type) String() string {
	if t == 0 {
		return ""
	}
	out := ""
	for _, c := range []Type{
		TypeAssistedLiving, TypeNursingHome, TypeHospital, TypePsychiatricHospital,
		TypeLongTermHospital, TypeCorrectional, TypeFederalCorrectional, TypeShelter,
		TypeHalfwayHouse, TypeSeniorLiving, TypeHospice, TypeHigherEducation, TypeOther,
	} {
		if t&c != 0 {
			if out != "" {
				out += ","
			}
			out += typeToCode[c]
		}
	}
	return out
}
