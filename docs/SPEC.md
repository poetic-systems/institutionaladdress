Status: DRAFT for sign-off (owning partners: Jacob / Ben). Not yet implemented. Home on approval: docs/SPEC.md in the recreated poetic-systems/institutionaladdress.

# `institutionaladdress` — Technical Specification

Go module: `institutionaladdress` · Repo: `poetic-systems/institutionaladdress` (public) · Code license: Apache-2.0

This document is the complete build specification for the module. It is written so that a builder can implement it without asking questions. Judgment calls flagged during drafting are resolved inline and logged in §12.

---

## 1. Purpose & scope

### 1.1 The question the module answers

> Is this street address a known institution (nursing home, shelter, correctional facility, etc.), and what kind?

Patient-matching rules lean heavily on address agreement. Institutional addresses are shared by large numbers of unrelated people, so address agreement at those addresses is weak evidence. This module supplies the list of known institutional addresses plus the institution **type**, so consumers can discount or drop address evidence at those addresses.

### 1.2 What ships

- A Go library exposing `Lookup(street, city, state, zip5) (Match, bool)` (§7).
- A committed default `institutions.bin` built from **Tier-1 sources only**, plus a generated `NOTICE` (§9, §11). The module works out of the box: `go get` → `Lookup`.
- Two pipeline functions — collect and build (§2) — plus the canonical source registry `sources.yaml` (§4).

### 1.3 Provenance & dependencies

Collectors are written in Go from each source's public documentation and APIs (§2.3). Address normalization is provided by the pinned `go-projectusat` dependency (§6.3), not reimplemented here. Data is drawn from the public sources recorded in `sources.yaml` (§4). We emit our own FHIR extension URLs and code systems (§5) and make our own per-source license determinations (§4). b.well's NDJSON file is supported **only** as an optional input a consumer may supply at their own risk, read through a small compatibility adapter inside Function 2 (§2.2, §5.5).

### 1.4 Policy decision — type only, no policy labels

This resolves the open question from `patientmatchingorg-3m4p1#9`:

> The module returns **institution type only**. It does NOT inherit b.well's `block_household_rules` / `review` policy labels. The consumer maps type → their own policy.

Rationale: we ship factual type data, not policy judgments. This keeps policy decisions with the party that owns the matching rules.

### 1.5 Out of scope

- The patient-matching algorithm itself and any consumer-side policy mapping.
- Any repository, code, or git operations — this document is a spec only; the repo is built after partner sign-off.

---

## 2. Architecture — two functions

The pipeline has exactly two functions. **All license gating lives in Function 1.** Function 2 is mechanical and license-blind.

```
   public data sources                    sources.yaml
   (federal, state registries,            (canonical config +
    Overture Maps, ...)                    per-source license gating)
         │                                        │
         ▼                                        ▼
┌────────────────────────────────────────────────────────────┐
│  FUNCTION 1 — collect → NDJSON                             │
│                                                            │
│  Go collectors, one per source.                             │
│  Applies license gating per sources.yaml:                   │
│    default ON  = licensed + attribution-only                │
│    default OFF = public-record-unconfirmed, conditional,    │
│                  excluded (explicit opt-in only)            │
│  Emits FHIR R4 Organization NDJSON in OUR namespace.        │
│                                                            │
│  ★ ALL LICENSE GATING LIVES HERE ★                          │
└──────────────────────────────┬─────────────────────────────┘
                               ▼
                       institutions.ndjson
                               │
                               ▼
┌────────────────────────────────────────────────────────────┐
│  FUNCTION 2 — NDJSON → bin                                 │
│                                                            │
│  Mechanical, LICENSE-BLIND hash-table builder.              │
│  Accepts any compatible NDJSON:                             │
│    (a) ours from Function 1                                 │
│    (b) b.well's file via the compatibility adapter          │
│    (c) a consumer's own NDJSON                              │
│  Zero license filtering. Emits institutions.bin (+ NOTICE). │
└──────────────────────────────┬─────────────────────────────┘
                               ▼
                  institutions.bin  +  generated NOTICE
```

### 2.1 Function 1 — collect → NDJSON

- Go collectors fetch public sources (federal APIs, state portals/downloads, Overture Maps).
- Each collector is gated by its source record in `sources.yaml` (§4): a source is collected only if its effective enablement is true under the gating rules of §3.2.
- Output: FHIR R4 `Organization` NDJSON (one resource per line) in our namespace (§5), carrying institution-type extensions and provenance/attribution extensions.
- Default behavior = Tier-1 sources only. Opt-in sources are added as licenses land (§8, §10).

### 2.2 Function 2 — NDJSON → bin

- Mechanical builder: reads compatible NDJSON, normalizes addresses, computes keys, sorts, writes `institutions.bin` (§6).
- **License-blind:** it performs zero license filtering. It cannot tell whether a record was licensed, excluded, or consumer-supplied, and it does not care. License decisions are made upstream (Function 1) or by the consumer supplying input.
- Input modes:
  - **Mode `ours`** (default): NDJSON produced by Function 1 in our namespace.
  - **Mode `bwell`**: b.well's NDJSON file, read through the compatibility adapter (§5.5). This is an optional convenience for consumers who already hold that file; they supply it at their own risk. The adapter maps type codes and **discards** b.well policy labels.
  - **Mode `custom`**: a consumer's own NDJSON conforming to our schema (§5).
- Emits `institutions.bin` and a generated `NOTICE` (§9).

### 2.3 Collector provenance rule

Collectors are written in Go from each source's public documentation and APIs. Each collector reads its source's live endpoint or published download and maps the returned fields to our schema (§5).

---

## 3. Source & bucket model

### 3.1 Records and buckets

- **Every data source is its own record** with a `license_status`. There is no such thing as a "bucket license" — a bucket is only a label/grouping over source records.
- **Toggles are per-source**, because licenses arrive one state at a time. However, a whole tier can be enabled at once (bulk toggle, §4.4).

### 3.2 `license_status` enum and gating

| `license_status` | Meaning | Default | Gate |
|---|---|---|---|
| `licensed` | Zero-condition license or public domain; redistribution confirmed | **ON** | None |
| `attribution-only` | Redistribution allowed with credit | **ON** | Carrying credit — the build does this automatically (§9) |
| `public-record-unconfirmed` | Public record, no explicit redistribution grant found | OFF | Explicit opt-in; building org must have licensing in place |
| `conditional` | Terms restrict use (e.g., unaltered/noncommercial) and conflict with hashed derivation | OFF | Explicit opt-in; written permission required first |
| `excluded` | Restrictive terms or unresolved rights conflict | OFF | Not enabled by poetic-systems; consumer assumes all risk |

Rules:

1. **Default-on:** `licensed` (zero-condition) AND `attribution-only`. The only gate for attribution sources is carrying credit, which the build does automatically.
2. **Default-off ("operationalizing"):** `public-record-unconfirmed`, `conditional`, `excluded`. Enabled only when the building org has licensing in place for that source.
3. **Attribution is always carried in output regardless of tier.** Whenever a source carries an attribution requirement, the credit appears in the NDJSON provenance and in the generated NOTICE — even if the source is later toggled off or its status changes.

### 3.3 The three tiers

| Tier | Name | Contents | Default state |
|---|---|---|---|
| **Tier 1** | Default on | Verified redistribution terms: federal public domain + attribution sources we can comply with | ON |
| **Tier 2** | Opt-in | "Public record" sources with no explicit redistribution grant | OFF until licensing confirmed |
| **Tier 3** | Excluded | Restrictive/conditional terms that conflict with hashed derivation, plus already-excluded upstream sources | OFF; poetic-systems will not enable |

### 3.4 Full source assignment table

A source is assigned to Tier 1 (default ON) only when its redistribution terms have been verified against the source's own page; `sources.yaml` records the grounding `url`. Sources whose terms could not be verified are held at `public-record-unconfirmed` (Tier 2, OFF) with the evidence and the open question recorded — they are not asserted as licensed. Assignments are revisited as verification lands.

#### Tier 1 — federal / public domain (verified; no attribution required, citations courtesy)

| Source | Basis | Covers (our type codes) |
|---|---|---|
| CMS Care Compare (nursing homes, hospitals, hospice, long-term care hospitals) + Provider of Services (POS) | Federal PD by rule — 17 U.S.C. §105 | `nursing_home`, `hospital`, `hospice`, `long_term_hospital` |
| NCES IPEDS — Institutional Characteristics, Directory information (HD) | Federal PD; data.gov metadata lists CC0 1.0; cite U.S. Dept of Education, IES | `higher_education_campus` |
| Federal Bureau of Prisons (BOP) locations | Federal PD by rule | `federal_correctional` |

#### Tier 1 — state registries, verified no-attribution (citations courtesy)

Verified against the source's own terms/metadata; `sources.yaml` records the grounding `url` and evidence:

| Source | Basis (verified) | Covers (our type codes) |
|---|---|---|
| Colorado — CDPHE Health Facilities | Dataset `licenseInfo`: "There are no restrictions and legal prerequisites for using this data set" | `nursing_home`, `hospital`, `assisted_living` |
| New York — Health Facility General Information (OPEN-NY) | OPEN-NY Terms of Use: no attribution, no license re-posting, no share-alike, no pre-approval; lawful use only | `nursing_home`, `hospital`, `assisted_living`, `hospice` |
| Pennsylvania — Licensed Personal Care Homes (DHS) | Socrata license: "Public Domain U.S. Government" | `assisted_living` |

#### Held unverified (Tier 2, OFF)

| Source | What verification found |
|---|---|
| HIFLD Prison Boundaries | HIFLD Next is a community revival of the shut-down DHS HIFLD Open portal (Data Rescue Project archive); no license stated in the mirror's metadata/README. Original federal (likely PD) basis not confirmed at the current host. |

#### Tier 1 — attribution-only (default ON with credit carried)

| Source | Basis / required credit | Covers |
|---|---|---|
| Overture Maps Places | Multi-license per source: CDLA Permissive 2.0 (Meta, Microsoft, BrightQuery, PinMeTo, DAC, Uberall, Krick, Birdeye, RenderSEO, OpenTravel) + Foursquare Apache-2.0 (incl. its NOTICE) + AllThePlaces CC0. Provider list changes per release; authoritative at docs.overturemaps.org/attribution | National. Overture categories map to our codes: `jail_or_prison`→`correctional`, `assisted_living_facility`→`assisted_living`, `retirement_home`→`senior_living`, `homeless_shelter`→`shelter`, `halfway_house`→`halfway_house` |
| Utah Licensed Health Care Facilities (UGRC SGID) | CC BY 4.0 — credit UGRC, license link, note changes, include UGRC disclaimer | Health facilities (`nursing_home`, `hospital`, `assisted_living`, `hospice`) — not correctional |
| California — CDSS Community Care Licensing Facilities | CC BY (CKAN `license_id=cc-by`) — credit CDSS CCLD | `assisted_living` (CCL ≠ skilled nursing) |
| New Jersey — licensed health facilities (Acute-Care + All_LTC) | N.J.S.A. 52:18A-234.5 (license-free reuse) + NJGIN policy (derivative marking, credit requested) — carried as attribution | `nursing_home`, `hospital`, `assisted_living`, `hospice` |
| Tennessee | Credit originating agency (tn.gov) + URL; no implied endorsement; non-misleading presentation | State facilities — **deferred to a separate PR** (§12.1) |

> **Resolved — Tennessee via separate PR.** b.well listed TN under "Conditional"; our read is its condition (credit + non-misleading) is compatible with hashed derivation. Rather than settle the tier here, TN's inclusion and tier assignment land in their own PR so the license question is resolved on its own. TN is not part of the initial default build.

#### Tier 2 — opt-in (public record, no explicit redistribution grant)

| Source | Basis |
|---|---|
| 16 states: AZ, FL, GA, IA, MA, MD, MN, MO, NV, OK, OR, SC, NE, LA, WI, WV | "Public record, no reuse terms found" |
| Princeton assisted-living dataset (`antonstengel/assisted-living-data`) | No license; compiled from state public records. Cite the paper "Assisted Living in the United States: an Open Dataset" (arXiv 2212.14092) as courtesy |

Enabled only when the building org confirms redistribution rights for derived/hashed forms (§8.3).

#### Tier 3 — excluded

| Source | Basis | Status |
|---|---|---|
| Texas (HHSC) | Conditional: noncommercial/nonprofit, **unaltered**, credit + disclaimer. Hashing = alteration | **Pending written permission for a hashed derivative** (§8.3) |
| North Carolina (DHSR) | Conditional: noncommercial, **unaltered** | **Pending permission** |
| Indiana | Restrictive: personal use only, no redistribution | Excluded |
| Kentucky | Restrictive: fair use only | Excluded |
| Virginia | Restrictive: fair use; written permission otherwise | Excluded |
| Michigan | Restrictive: no commercial/resale without agreement | Excluded |
| Alaska | Footer asserts copyright; republishing needs approval, unverified | Excluded |
| Prison Policy Initiative (PPI) facility lists | No stated reuse terms for the data | Excluded |

---

## 4. Configuration — `sources.yaml`

### 4.1 Role and ownership

A committed `sources.yaml` in the repo is the **canonical** record of what poetic-systems has licensed. It serves double duty as config and outreach tracker (§8).

- **Canonical:** lives in the repo, grows via PR as each state signs off.
- **Ownership:** owned by poetic-systems until another entity (e.g., patientmatching.org / CMS HTE workgroup) takes over. On handoff, ownership transfers with the file; the schema stays stable.
- **Consumer override/extend:** consumer building-orgs can override or extend locally to enable sources they have licensed themselves, **without forking** (§4.4).

### 4.2 Per-source record fields

| Field | Type | Required | Description |
|---|---|---|---|
| `id` | string | yes | Unique, stable source identifier (kebab-case). Merge key for overrides. |
| `name` | string | yes | Human-readable source name |
| `jurisdiction` | enum | yes | `federal` \| `state` \| `national` \| `vendor` |
| `jurisdiction_code` | string | state sources | Two-letter state code; null otherwise |
| `publisher` | string | yes | Issuing agency/organization |
| `url` | string | recommended | Canonical dataset/portal page grounding the name, terms, and attribution |
| `kind` | enum | yes | `registry` \| `boundary` \| `dataset` \| `places` |
| `institution_types_covered` | list | yes | Our type codes (§5.4) this source can produce |
| `license_status` | enum | yes | `licensed` \| `attribution-only` \| `public-record-unconfirmed` \| `conditional` \| `excluded` (§3.2) |
| `tier` | int | yes | 1 \| 2 \| 3 — kept explicit for readability; must agree with `license_status` per §3.3 |
| `default_enabled` | bool | computed | Derived from `license_status`: true for `licensed`/`attribution-only`, false otherwise. May be overridden locally (§4.4) |
| `attribution.required` | bool | yes | Whether credit must be carried |
| `attribution.credit` | string | if required | Credit text emitted into NOTICE |
| `attribution.citation` | string | recommended | Courtesy citation (e.g., IPEDS/IES) |
| `attribution.license_text_ref` | path | if applicable | Repo-relative path to bundled license text (e.g., CDLA full text) |
| `outreach.status` | enum | yes | `not-required` \| `queued` \| `contacted` \| `awaiting-response` \| `terms-received` \| `ask-denied` \| `no-response` |
| `outreach.agency` | string | if outreach | Agency contacted |
| `outreach.contact` | string | if outreach | Contact person/channel (keep sensitive details out of public issues — §8.2) |
| `outreach.last_contact_date` | date | if outreach | ISO date of most recent contact |
| `outreach.ask` | string | if outreach | The specific ask made (§8.3) |
| `outreach.terms_received` | string | if received | Summary of terms received, with pointer to any written permission |
| `outreach.notes` | string | optional | Free text |

### 4.3 Example record

```yaml
schema_version: 1
sources:
  - id: utah-ugrc-facilities
    name: "Utah Licensed Health Care Facilities (UGRC SGID)"
    jurisdiction: state
    jurisdiction_code: UT
    publisher: "Utah Dept of Health & Human Services (DHHS) / Utah Geospatial Resource Center (UGRC)"
    url: "https://opendata.gis.utah.gov/datasets/utah-licensed-health-care-facilities/about"
    kind: registry
    institution_types_covered: [nursing_home, hospital, assisted_living, hospice]
    license_status: attribution-only
    tier: 1
    default_enabled: true
    attribution:
      required: true
      credit: "Data courtesy of the Utah Geospatial Resource Center (UGRC) SGID, CC BY 4.0 (https://creativecommons.org/licenses/by/4.0/). Changes noted."
      citation: ""
      license_text_ref: licenses/CC-BY-4.0.txt
    outreach:
      status: not-required
      agency: ""
      contact: ""
      last_contact_date: ""
      ask: ""
      terms_received: ""
      notes: "CC BY 4.0 confirmed on dataset + UGRC policy; credit + license link + note changes + UGRC disclaimer."
```

### 4.4 Override / extend semantics (consumers)

- A consumer may supply a **local override document** (path given by env var `INSTITUTIONALADDRESS_SOURCES` or a builder/library option). It is merged over the canonical file, per source, keyed by `id`.
- An override record may:
  - flip `default_enabled` to `true` for a source the consumer has licensed themselves (e.g., a Tier-2 state the consumer's org has rights to);
  - add **new** source records not present in the canonical file;
  - never weaken an attribution requirement.
- **Tier bulk toggle:** a consumer may enable all sources of a tier at once (`tier: 2, enable_all: true`) — still per-source in effect, but expressed as one switch.
- Overrides are local only; they are not committed back to the canonical file and do not fork it.

---

## 5. Data schema & namespace

### 5.1 Resource shape

Function 1 emits **FHIR R4 `Organization`** resources, one per NDJSON line. Minimal required shape:

```json
{
  "resourceType": "Organization",
  "id": "ut-ugrc-000123",
  "name": "Example Care Center",
  "address": [{
    "line": ["123 Main St"],
    "city": "Springdale",
    "state": "UT",
    "postalCode": "84767"
  }],
  "extension": [
    {
      "url": "https://poetic.systems/fhir/StructureDefinition/institution-type",
      "valueCoding": {
        "system": "https://poetic.systems/fhir/CodeSystem/institution-type",
        "code": "nursing_home"
      }
    }
  ]
}
```

Notes:

- `address[0].postalCode` may be ZIP or ZIP+4; the builder truncates to the first 5 digits (ZIP5) for keying (§6.3).
- `name` is carried for human readability and debugging; Function 2 ignores it.
- A resource may carry **multiple** `institution-type` extensions (one per type bit that applies).

### 5.2 Our namespace (NOT b.well's)

All extension URLs and code systems use the poetic-systems namespace. b.well's `...icanbwell.com/fhir/` URLs are never emitted by Function 1.

| Item | URL |
|---|---|
| Institution-type extension | `https://poetic.systems/fhir/StructureDefinition/institution-type` |
| Institution-type code system | `https://poetic.systems/fhir/CodeSystem/institution-type` |
| Source provenance extension | `https://poetic.systems/fhir/StructureDefinition/institution-source` (valueString = source `id` from §4) |
| Attribution extension | `https://poetic.systems/fhir/StructureDefinition/institution-attribution` (valueString = credit text; emitted whenever `attribution.required` is true, regardless of tier) |

> **Resolved — namespace.** `poetic.systems` is the namespace for now (current owner). Handoff to patientmatching.org is neither planned nor ruled out, so no migration is scheduled; the re-issue-under-new-namespace-with-versioned-migration-note path stays documented as a contingency only.

### 5.3 Type extensions

- One extension per applicable type, URL as above, `valueCoding.system` = our code system, `valueCoding.code` = one of the codes in §5.4.
- Function 2 reads these extensions to populate the type bitset (§6). Unknown codes are ignored (a resource with no recognized codes contributes no bits and is skipped by the builder).

### 5.4 Type taxonomy — rich, 2-byte bitset (13 types, bits 0–12)

The taxonomy preserves residential/office/mixed distinctions as **facts**, not policy labels, so consumers have enough signal to derive their own policy (§1.4). Bits 13–15 are reserved.

| Bit | Code | Meaning |
|---|---|---|
| 0 | `assisted_living` | Assisted living facility |
| 1 | `nursing_home` | Nursing home / skilled nursing facility |
| 2 | `hospital` | Hospital (acute care) |
| 3 | `psychiatric_hospital` | Psychiatric hospital |
| 4 | `long_term_hospital` | Long-term hospital |
| 5 | `correctional` | State/local jail or prison |
| 6 | `federal_correctional` | Federal correctional facility |
| 7 | `shelter` | Homeless shelter |
| 8 | `halfway_house` | Halfway house |
| 9 | `senior_living` | Independent/retirement living, non-medical |
| 10 | `hospice` | Hospice |
| 11 | `higher_education_campus` | Higher education campus |
| 12 | `other` | Other institution (factual catch-all) |

> **Resolved — taxonomy ratified.** The 13-type list and bit assignments are approved as proposed; bits 13–15 remain reserved. Once `institutions.bin` ships, bit assignments are ABI and cannot change without a format version bump.

### 5.5 b.well-compatibility adapter (Function 2, mode `bwell` only)

The adapter exists solely so Function 2 can read b.well's NDJSON file as an optional consumer-supplied input. It maps b.well `institution_type` codes to our type codes:

| b.well code | Our code (bit) |
|---|---|
| `assisted_living` | `assisted_living` (0) |
| `nursing_home` | `nursing_home` (1) |
| `hospital` | `hospital` (2) |
| `homeless_shelter` | `shelter` (7) — note the name difference |
| `correctional` | `correctional` (5) |
| `halfway_house` | `halfway_house` (8) |
| `psychiatric_hospital` | `psychiatric_hospital` (3) |
| `federal_correctional` | `federal_correctional` (6) |
| `long_term_hospital` | `long_term_hospital` (4) |
| `senior_living` | `senior_living` (9) |
| `hospice` | `hospice` (10) |
| `higher_education_campus` | `higher_education_campus` (11) |

Adapter rules:

- b.well codes not listed above are mapped to `other` (bit 12).
- The adapter **DISCARDS** b.well's `match_policy` (and any `block_household_rules`/`review` labels). We do not inherit their policy judgments (§1.4).
- The adapter never emits b.well-namespace URLs; output NDJSON from Function 2 remains in our schema.

---

## 6. `.bin` format

`institutions.bin` is a sorted array of fixed **10-byte** records. **No header.**

### 6.1 Byte layout

| Bytes | Field | Encoding |
|---|---|---|
| 0–7 | Key: FNV-1a 64 of normalized `STREET\|ZIP5` | Unsigned 64-bit integer, **big endian** |
| 8–9 | Institution-type bitset (§5.4) | Unsigned 16-bit, **big endian** |

- There is **NO policy byte** — dropped per decision §1.4.
- Records are sorted ascending by key (bytes 0–7). Lookup is binary search by key.
- A record with an empty bitset (no recognized types) is not written; the builder skips such resources.

### 6.2 Endianness (uniform big endian)

Both fields are **big endian**:

- The **key** (bytes 0–7): FNV-1a 64, big endian, matching the conventional serialization.
- The **type bitset** (bytes 8–9): unsigned 16-bit, big endian.

A single endianness convention throughout the record keeps the format easy to document, implement, and port across languages; there is no technical advantage to mixing conventions here.

### 6.3 Key construction (normative)

1. Form the input string: `"<street>, <city>, <ST> <zip5>"` — street line, comma-space, city, comma-space, state abbreviation, space, 5-digit ZIP.
2. Pass it through go-projectusat's `WithMatchingNormalization`.
3. `STREET` = the **first line** of that normalization output.
4. Key input string = `STREET + "|" + ZIP5`.
5. Key = FNV-1a 64-bit hash of that string (offset basis `0xcbf29ce484222325`, prime `0x100000001b3`), serialized big endian into bytes 0–7.

`Lookup` (§7) must apply the identical normalization to produce its probe key. ZIP+4 inputs are truncated to the first 5 digits before step 1.

### 6.4 Cross-language ports

Other languages that build or read `.bin` **must reproduce go-projectusat's `WithMatchingNormalization` exactly**. To make this verifiable, the repo publishes a test-vector file (`testdata/normalization-vectors.json`) mapping sample `"line, city, ST zip5"` inputs to their expected first-line `STREET` output and expected 64-bit keys. Ports validate against these vectors before shipping.

---

## 7. Lookup API

```go
// Type is the institution-type bitset (§5.4). Bits 0–12 are defined; 13–15 reserved.
type Type uint16

const (
    TypeAssistedLiving      Type = 1 << 0
    TypeNursingHome         Type = 1 << 1
    TypeHospital            Type = 1 << 2
    TypePsychiatricHospital Type = 1 << 3
    TypeLongTermHospital    Type = 1 << 4
    TypeCorrectional        Type = 1 << 5
    TypeFederalCorrectional Type = 1 << 6
    TypeShelter             Type = 1 << 7
    TypeHalfwayHouse        Type = 1 << 8
    TypeSeniorLiving        Type = 1 << 9
    TypeHospice             Type = 1 << 10
    TypeHigherEducation     Type = 1 << 11
    TypeOther               Type = 1 << 12
)

// Match is the result of a Lookup. It is extensible: fields may be added
// later (sources, data-collected date, beds, confidence, …) without breaking
// the Lookup signature. Consumers should construct/read it by field name.
type Match struct {
    Types Type // rich institution-type bitset (§5.4)
    // room for future fields
}

// Lookup reports whether the given address is a known institutional address
// and, if so, which institution types apply. It returns type only — no policy
// labels (§1.4). The bool is false when the address is not in the table.
func Lookup(street, city, state, zip5 string) (Match, bool)
```

Requirements:

- `Lookup` normalizes its inputs exactly as §6.3 and binary-searches `institutions.bin`.
- It returns **type only**. Any policy decision (discount address evidence, block household rules, flag for review) is the consumer's, derived from `Types`.
- The struct is deliberately extensible so future fields can be added without a signature change.

---

## 8. Licensing workflow

### 8.1 One file serves both config and tracker

Each source record in `sources.yaml` carries outreach status (§4.2: agency, contact, date, ask, terms received) alongside `license_status`. The same file is the runtime gate and the licensing tracker.

Supporting surfaces:

- **README licensing summary** — human-readable table of every source, its tier, `license_status`, and outreach state. Updated in the same PR as any `sources.yaml` change.
- **GitHub issues** — one issue per active licensing effort for public status updates. **Sensitive correspondence stays out of public issues** (see resolved note below).

> **Resolved — public outreach detail.** Public GitHub issues carry agency name, ask category, and status only. Contact names, emails, and verbatim correspondence stay in `sources.yaml`/private notes, out of public issues.

### 8.2 Ownership until handoff

`sources.yaml` is owned by poetic-systems until another entity (e.g., patientmatching.org / CMS HTE workgroup) takes over. It grows via PR as each state signs off. On handoff, the file and its schema transfer together.

### 8.3 Standard asks, framed around privacy-preserving hashed use

The module only ever redistributes **hashed derivatives**: FNV-1a keys of normalized street+ZIP plus type bits. No names, no facility identities. Asks are framed accordingly:

| Bucket | Ask |
|---|---|
| **Conditional (TX, NC)** | Written permission to redistribute a **hashed derivative** — no names, no facility identities; hash + type bits only. Until received, source stays Tier 3 / OFF. |
| **Public record (Tier 2)** | Confirm redistribution rights for derived/hashed forms. Until confirmed, source stays OFF. |
| **Attribution (Overture, UT, TN) and federal/open** | No ask — comply and credit (§9). |

### 8.4 Pre-launch legal sanity-check

A legal sanity-check of the Tier-1 source set is recommended before launch. It is lighter than a full review because the questionable sources are already excluded (Tier 3). Scope: confirm each Tier-1 basis (PD rule, open-state terms, attribution licenses) and the hashed-derivative compatibility argument.

---

## 9. Attribution & NOTICE

### 9.1 Generated, never hand-maintained

`NOTICE` is **emitted by the build**, not hand-written. The builder aggregates:

1. every source's `attribution.credit` / `attribution.citation` from `sources.yaml`, resolved via the provenance extension (§5.2) on each NDJSON record;
2. bundled license texts referenced by `attribution.license_text_ref`.

Because attribution is always carried regardless of tier (§3.2 rule 3), a source toggled off still has its credit requirements recorded; if it is later re-enabled, its NOTICE entry is already correct.

For Function 2 inputs that are not ours (b.well mode, custom mode), provenance may be unresolvable; the NOTICE then states that the input was consumer-supplied and attribution/redistribution responsibility rests with the consumer.

### 9.2 Tier-1 attribution requirements to carry

| Source | Requirement carried in NOTICE |
|---|---|
| Overture Maps Places | Full CDLA Permissive 2.0 text (bundled) + per-source notices (Meta, Microsoft, BrightQuery, PinMeTo, DAC, Uberall, Krick, Birdeye, RenderSEO, OpenTravel) + **Foursquare Apache-2.0 license + NOTICE (Copyright 2024 Foursquare Labs, Inc.)** + AllThePlaces CC0 statement. Provider list is per-release; carry the authoritative list from docs.overturemaps.org/attribution |
| Utah Licensed Health Care Facilities (UGRC SGID) | CC BY 4.0 credit to UGRC + license link + note of changes + UGRC disclaimer (for data distributions) |
| California — CDSS Community Care Licensing | CC BY credit to CDSS CCLD + license link (bundled CC-BY-4.0) |
| New Jersey — licensed health facilities | Credit NJ DOH / NJOIT (NJOGIS) + mark as derivative product + note changes (NJGIN policy) |
| Tennessee | Credit originating agency (tn.gov) + URL; no implied endorsement; non-misleading presentation — **deferred, separate PR** (§3.4) |
| NCES IPEDS | Citation: U.S. Dept of Education, Institute of Education Sciences (courtesy; PD by rule) |

Federal PD sources (CMS Care Compare/POS, BOP, IPEDS) require no attribution; courtesy citations are included where available.

---

## 10. Build phases (collector phasing)

| Phase | Scope | Output / gate |
|---|---|---|
| **Phase 1** | Verified Tier-1: federal PD (CMS, BOP, IPEDS), state registries (CO, NY, PA), Overture Maps, attribution states (UT, CA, NJ) | Produces the **default `institutions.bin`** shipped with the module |
| **Phase 2** | HIFLD Prison Boundaries (held unverified) | Added once its license is confirmed at the current host |
| **Phase 3** | Tier-2 public-record states (AZ, FL, GA, IA, MA, MD, MN, MO, NV, OK, OR, SC, NE, LA, WI, WV) + Princeton dataset | Enabled as licensing is confirmed per §8.3; opt-in |
| **Phase 4** | Tier-3 conditional: Texas (HHSC), North Carolina (DHSR) | Pending written permission for hashed derivative (§8.3); not enabled until received |

Each phase lands as a PR that updates `sources.yaml`, adds/updates collectors, regenerates the default `.bin` and `NOTICE`, and updates the README licensing summary. Tennessee is deferred to its own separate PR (§3.4), outside Phases 1–2.

---

## 11. Distribution & legal

- **Public repo from the start.** `poetic-systems/institutionaladdress` is public; no private incubation.
- **Code license:** Apache-2.0.
- **Default artifact:** Tier-1-only `institutions.bin` + generated `NOTICE` bundled in the repo, so `go get` → `Lookup` works out of the box (§1.2).
- **Rebuild cadence:** the default `.bin` is rebuilt whenever a license lands (phase PRs, §10).
- **Legal sanity-check:** recommended pre-launch on the Tier-1 source set (§8.4). Lighter than a full review because questionable sources are excluded.
- **Responsibility boundary:** Function 2 is license-blind (§2.2). The shipped default `.bin` contains only Tier-1 data. When a consumer enables Tier-2/Tier-3 sources or supplies their own NDJSON (including b.well's file), **the consumer assumes responsibility for that input's licensing**. The module neither verifies nor warrants consumer-supplied inputs.
- **Data artifact terms:** the default `.bin` is redistributable under the terms of its Tier-1 constituents as recorded in `NOTICE`; it carries no separate license of its own beyond those attributions.

---

## 12. Judgment calls — resolved at partner review

All six items flagged during drafting are resolved (owning partners, this review):

1. **Tennessee tier assignment (§3.4).** Resolved: TN deferred to its own separate PR; not part of the initial default build. The tier/license question is settled there.
2. **Type taxonomy list and bit assignments (§5.4).** Ratified as proposed — 13 types, bits 0–12, bits 13–15 reserved. ABI once `.bin` ships.
3. **Endianness (§6.2).** Resolved: both fields big endian (uniform convention; no technical reason to mix).
4. **Public outreach detail (§8.1).** Confirmed: public issues carry agency + ask category + status only; contact names/emails/correspondence stay private.
5. **Namespace URL (§5.2).** `poetic.systems` for now. Handoff to patientmatching.org is neither planned nor ruled out; the migration path is a documented contingency, not a schedule.
6. **Normalization test vectors (§6.4).** Confirmed: publish `testdata/normalization-vectors.json` and pin the go-projectusat version for cross-language key compatibility.

---

*End of spec. No code, repository, or git operations are implied by this document; it is the build target for `docs/SPEC.md` after partner sign-off.*