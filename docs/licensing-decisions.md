# Licensing decision log — `institutionaladdress`

**Status: DRAFT for review. Not legal advice.**

This log records every per-source licensing decision in [`sources.yaml`](../sources.yaml):
the basis, the evidence it was checked against, who/what verified it, and the open
questions. It exists because this module feeds **healthcare patient-matching policy**,
so the right to redistribute each source as a hashed derivative must be reviewable and
signed off — not asserted.

- **Verified by:** automated agent review (Claude) on behalf of poetic-systems,
  2026-12-16, against each source's own public terms/metadata. This is a factual
  gather, **not a legal determination**.
- **Sign-off:** every default-ON decision below is **PENDING** owning-partner (Jacob /
  Ben) + counsel review. A decision is not final until the sign-off tracker is updated.
- **Sync:** this log reflects `sources.yaml` as of the commit that introduced it. Update
  it in the same PR whenever a source's `license_status`, attribution, or terms change.

---

## 0. The cross-cutting question counsel must answer

The module ships **only 64-bit hashes of normalized street+ZIP5 keys plus institution-type
bits — no facility names or other identifying data** (`docs/SPEC.md` §6, §11). The whole
model rests on the claim that this **hashed derivative** is compatible with each source's
redistribution terms, including:

- **Attribution licenses** (CC BY, CDLA, Apache): does a nameless hash table still trigger
  the attribution / license-text / NOTICE obligations, and are we satisfying them?
- **"Unaltered" terms** (TX HHSC, NC DHSR): hashing is an alteration, so these are held
  pending written permission (§8.3). Confirm that reading.
- **CDLA "Results" vs "Data"** (Overture): CDLA-Permissive-2.0 §3.1 imposes nothing on
  "Results" (computational analysis) but §2.1 requires the license text with shared "Data."
  Which is a hash table? We carry the license text regardless, but counsel should confirm.

**This argument is asserted in the spec but not legally validated. It is the single most
important item for counsel.** Until it is confirmed, treat every default-ON decision as
provisional.

---

## 1. Default-ON — federal / public domain

### cms-care-compare-pos — licensed (Tier 1)
- **Basis:** U.S. federal government work, public domain by rule, 17 U.S.C. §105.
- **Evidence:** https://data.cms.gov/provider-data/ (collector resolves current CSVs via the
  provider-data metastore; dataset ids 4pq5-n9py, xubh-q36u, yc9t-dgbk, azum-44iv).
- **Verified:** federal PD by rule; live data fetched during collector development.
- **Caveats:** none material. Covers nursing_home, hospital, hospice, long_term_hospital.
- **Sign-off:** PENDING (low risk).

### nces-ipeds — licensed (Tier 1)
- **Basis:** federal PD; data.gov catalog metadata lists **CC0 1.0**.
- **Evidence:** https://nces.ed.gov/ipeds/datacenter/DataFiles.aspx ;
  https://catalog.data.gov/dataset/ipeds-institutional-characteristics-directory-information-2023-24
- **Verified:** data.gov DCAT `license` = CC0. Directory file HDyyyy carries name/address/city/state/zip.
- **Caveats:** courtesy citation to U.S. Dept of Education, IES. Covers higher_education_campus.
- **Sign-off:** PENDING (low risk).

### bop-locations — licensed (Tier 1)
- **Basis:** U.S. federal government work, public domain by rule, 17 U.S.C. §105.
- **Evidence:** https://www.bop.gov/PublicInfo/execute/locations?output=json&todo=query
- **Verified:** federal PD by rule; live JSON API fetched. Collector keeps `locationtype=inst`.
- **Caveats:** none material. Covers federal_correctional.
- **Sign-off:** PENDING (low risk).

---

## 2. Default-ON — state registries, no-attribution

### co-cdphe-health-facilities — licensed (Tier 1)
- **Basis:** dataset `licenseInfo`: *"There are no restrictions and legal prerequisites for
  using this data set"* + no-liability disclaimer.
- **Evidence:** https://geodata.colorado.gov/datasets/CDPHE::cdphe-health-facilities/about ;
  ArcGIS item `3cecd02e39f34ad0a4ee50de13cd87f8` `licenseInfo` (queried via arcgis.com sharing REST).
- **Verified:** ArcGIS item metadata, 2026-12-16.
- **Caveats / OPEN:** the CDPHE open-data portal footer separately indicates **CC BY 4.0** +
  State of Colorado ToS, and the portal labels the dataset "Custom License." I preferred the
  dataset-level `licenseInfo` ("no restrictions"). **This conflict needs a human to resolve** —
  if CC BY governs, reclassify attribution-only.
- **Sign-off:** PENDING — **resolve licenseInfo vs CC BY conflict.**

### ny-facilities — licensed (Tier 1)
- **Basis:** OPEN-NY Terms of Use — no attribution, no license re-posting, no share-alike, no
  pre-approval; lawful use only. Dataset sets no overriding license (Socrata `license: null`).
- **Evidence:** https://data.ny.gov/dataset/Health-Facility-General-Information/vn5v-hh5r ;
  https://data.ny.gov/dataset/OPEN-NY-Terms-Of-Use/77gx-ii52
- **Verified:** OPEN-NY ToU + Socrata view metadata, 2026-12-16.
- **Caveats / OPEN:** OPEN-NY grants a **non-exclusive, revocable license** — permissive but not
  irrevocable public domain. Covers nursing_home, hospital, assisted_living, hospice (Article 28/36/40/7).
- **Sign-off:** PENDING — **accept revocable-license basis?**

### pa-facilities — licensed (Tier 1)
- **Basis:** Socrata `license`: *"Public Domain U.S. Government"* (termsLink usa.gov/government-works).
- **Evidence:** https://data.pa.gov/Services-Near-You/Licensed-Personal-Care-Homes-Current-Statewide-Hum/pqf4-d4xn
- **Verified:** Socrata view metadata `license` field, 2026-12-16.
- **Caveats / OPEN:** this is a **state** dataset labeled "Public Domain **U.S. Government**."
  §105 covers *federal* works; this is a state PD dedication wearing a federal label. Intent is
  clearly PD but the legal basis is a state dedication, not §105. **Scope narrowed to
  assisted_living** (Personal Care Homes, DHS). Nursing-home/hospital data lives in DOH annual
  reports / the sais.health.pa.gov locator with no clear PD grant and is **not** included.
- **Sign-off:** PENDING — **confirm state PD dedication; confirm assisted_living-only scope.**

---

## 3. Default-ON — attribution-only (credit carried automatically)

### overture-maps-places — attribution-only (Tier 1)
- **Basis:** multi-license per source — CDLA-Permissive-2.0 (Meta, Microsoft, BrightQuery,
  PinMeTo, DAC, Uberall, Krick, Birdeye, RenderSEO, OpenTravel); Apache-2.0 (Foursquare);
  CC0-1.0 (AllThePlaces).
- **Evidence:** https://docs.overturemaps.org/attribution/#places ;
  Foursquare NOTICE https://opensource.foursquare.com/places-notice-txt/
- **Verified:** Overture attribution docs, 2026-12-16.
- **Caveats / OPEN:** provider list **changes per release** — carry the authoritative list at
  collection time. Foursquare Apache-2.0 requires license + NOTICE (`Copyright 2024 Foursquare
  Labs, Inc.`) + change notice. CDLA "Results vs Data" question (§0). Bundled CDLA text.
- **Sign-off:** PENDING.

### utah-ugrc-facilities — attribution-only (Tier 1)
- **Basis:** CC BY 4.0 (confirmed on dataset + UGRC policy).
- **Evidence:** https://opendata.gis.utah.gov/datasets/utah-licensed-health-care-facilities/about ;
  https://ugrc.utah.gov/documentation/policy/license
- **Verified:** dataset page + UGRC license policy, 2026-12-16.
- **Caveats / OPEN:** UGRC requires credit + license link + note of changes + **its disclaimer**
  for data distributions. Real dataset is "Utah Licensed Health Care Facilities" — health
  facilities, **not correctional** (an earlier draft wrongly listed correctional).
- **Sign-off:** PENDING.

### ca-cdss-community-care-licensing — attribution-only (Tier 1)
- **Basis:** CKAN `license_id = cc-by` (Creative Commons Attribution).
- **Evidence:** https://data.ca.gov/dataset/community-care-licensing-facilities
  (CKAN `package_show`), 2026-12-16.
- **Verified:** CKAN license metadata.
- **Caveats / OPEN:** a "No restrictions on public use" rights statement also exists; I went with
  the formal `license_id=cc-by`. **Confirm CC BY governs.** CCL licenses residential/assisted-living
  (RCFE, adult residential, foster family), **not skilled nursing (CDPH)** — types = assisted_living.
- **Sign-off:** PENDING — **confirm CC BY; confirm assisted_living-only scope.**

### nj-facilities — attribution-only (Tier 1)
- **Basis:** N.J.S.A. 52:18A-234.5 — agency open data "license-free, subject to reuse, and not
  subject to copyright restrictions." NJGIN Data Policy allows commercial use/redistribution
  without permission but requires derivative marking + requests credit.
- **Evidence:** https://data.nj.gov/w/mrzk-zrvp/default ;
  https://geoapps.nj.gov/njgin/documents/NJGIN_Disclaimer.pdf ; N.J.S.A. 52:18A-234.5.
- **Verified:** NJ statute + NJGIN Data Policy PDF, 2026-12-16.
- **Caveats / OPEN:** carried as attribution-only to satisfy credit + derivative marking (the
  safe read). Data is split: Acute-Care Facilities (data.nj.gov mrzk-zrvp) + All_LTC
  (healthapps.nj.gov/facilities/documents/All_LTC.xlsx). Confirm statute-based reuse for a hash table.
- **Sign-off:** PENDING.

---

## 4. Deferred / held

### tennessee-facilities — attribution-only, **disabled** (Tier 1, deferred)
- Held out of the initial build; specific dataset + terms not yet verified. Inclusion/tier
  settled in its own PR (`docs/SPEC.md` §12.1). **Sign-off: deferred.**

### hifld-prison-boundaries — public-record-unconfirmed, **disabled** (Tier 2)
- **Finding:** HIFLD Next is a community revival of the **shut-down DHS HIFLD Open portal**
  (Data Rescue Project archive). Neither the mirror's metadata nor README states a license.
- **Evidence:** https://hifld.publicenvirodata.org/collections/hifld/datasets/prison-boundaries-1 ;
  https://hifld.publicenvirodata.org/about
- **Open:** original was federal (likely PD) but that is not confirmed at the current host.
  Confirm terms (or locate the authoritative DHS source) before enabling. **Sign-off: held.**

---

## 5. Preliminary / unverified (default OFF — do not rely on these)

These assignments were inherited from the original b.well-informed drafting and have **not**
been independently verified. They are default-OFF. Verify per-source before enabling.

- **Tier 2 — public-record states (16):** AZ, FL, GA, IA, MA, MD, MN, MO, NV, OK, OR, SC, NE,
  LA, WI, WV. Basis asserted: "public record, no reuse terms found." **Unverified.**
- **Tier 2 — Princeton assisted-living** (`antonstengel/assisted-living-data`): no license;
  compiled from state public records. Courtesy citation arXiv 2212.14092. **Unverified.**
- **Tier 3 — conditional:** TX HHSC, NC DHSR — "unaltered" terms conflict with hashing; pending
  written permission (§8.3). **Terms not independently re-verified.**
- **Tier 3 — excluded:** IN, KY, VA, MI, AK, PPI — restrictive/no-reuse terms asserted.
  **Terms not independently re-verified.**

---

## 6. Sign-off tracker

| Decision | Owner | Counsel | Status |
|---|---|---|---|
| Hashed-derivative compatibility (§0) | Jacob / Ben | required | **OPEN — blocking** |
| CMS / IPEDS / BOP (federal PD) | Jacob / Ben | recommended | pending |
| CO — licenseInfo vs CC BY conflict | Jacob / Ben | recommended | **OPEN** |
| NY — revocable-license basis | Jacob / Ben | recommended | **OPEN** |
| PA — state PD dedication + scope | Jacob / Ben | recommended | **OPEN** |
| CA — CC BY + scope | Jacob / Ben | recommended | **OPEN** |
| NJ — statute + derivative marking | Jacob / Ben | recommended | **OPEN** |
| Overture / Utah attribution | Jacob / Ben | recommended | pending |
| HIFLD — confirm license | Jacob / Ben | recommended | held |
| Tier-2/3 preliminary assignments | Jacob / Ben | as enabled | unverified |

> Update this table in the PR that resolves each item. A source's `license_status` should not
> be treated as final for healthcare-policy use until its row is signed off.
