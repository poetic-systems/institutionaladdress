# institutionaladdress

Is this street address a known institution — and what kind?

A privacy-preserving Go lookup table for patient matching. Institutional addresses
(nursing homes, shelters, correctional facilities, hospital front desks) are shared by
large numbers of unrelated people, so *address agreement* at those addresses is weak
evidence in person-matching rules. This module supplies the list of known institutional
addresses plus the institution **type**, so consumers can discount or drop address
evidence where it matters.

The table holds only **64-bit hashes** of normalized street+ZIP5 keys and a 16-bit
institution-type bitset. It carries **no facility names** or other identifying data.

## Quick start

```go
package main

import (
    "fmt"

    "github.com/poetic-systems/institutionaladdress"
)

func main() {
    if m, ok := institutionaladdress.Lookup("GLEN RAY RD. BOX A", "ALDERSON", "WV", "24910"); ok {
        fmt.Println(m.Types) // federal_correctional
    }
}
```

`Lookup` returns **type only**. Any policy decision (discount address evidence, block
household rules, flag for review) is yours, derived from `Match.Types`. See
[docs/SPEC.md](docs/SPEC.md) §1.4 and §7.

## What's in the box

The pipeline is two decoupled functions:

- **Function 1 — collect:** clean-room Go collectors fetch public sources, apply license
  gating from [`sources.yaml`](sources.yaml), and emit FHIR `Organization` NDJSON in the
  poetic-systems namespace. All licensing gating lives here.
- **Function 2 — build:** a **license-blind** hash-table builder turns any compatible
  NDJSON (ours, or a consumer-supplied file via the b.well adapter) into
  `data/institutions.bin`. It does zero license filtering.

```sh
# Regenerate the default table from Tier-1 sources:
go run ./cmd/collect -out institutions.ndjson
go run ./cmd/build   -in institutions.ndjson -out data/institutions.bin
go run ./cmd/notice  -in institutions.ndjson -out NOTICE
```

## Data sources & licensing

Every source is a record in [`sources.yaml`](sources.yaml) carrying a `license_status`
and an outreach-tracker state. The default build (`data/institutions.bin`) includes only
**Tier-1** sources — federal public domain, explicitly open states, and attribution-only
sources whose credit the build carries automatically. **Tier-2** (public-record,
unconfirmed) and **Tier-3** (conditional/excluded) sources are off by default and enabled
per-source as licensing lands. See [docs/SPEC.md](docs/SPEC.md) §3.

Collectors land incrementally ([docs/SPEC.md](docs/SPEC.md) §10). The shipped default
table currently includes **CMS Care Compare / Provider of Services** (nursing_home,
hospital, hospice, long_term_hospital) and the **Federal Bureau of Prisons**
(federal_correctional); the remaining Tier-1 collectors are added in follow-up PRs.

Attribution is carried in the generated [`NOTICE`](NOTICE) and in the NDJSON provenance —
never hand-maintained. `NOTICE` lists only sources that actually contributed to the build.
Re-run `cmd/notice` whenever the built NDJSON or `sources.yaml` changes.

## White-room provenance

This module is a **white-room** build: it is not derived from any other registry's code,
data, or licensing decisions. Collectors are written from each source's public
docs/APIs. See [docs/SPEC.md](docs/SPEC.md) §1.3.

## Layout

- `docs/SPEC.md` — the full specification (the build contract).
- `sources.yaml` — canonical source registry + licensing/outreach tracker.
- `collectors/` — clean-room Go collectors (one per source).
- `cmd/collect`, `cmd/build`, `cmd/notice`, `cmd/gen_vectors` — the tools.
- `data/institutions.bin` — the default Tier-1 table (embedded by the library).
- `testdata/normalization-vectors.json` — cross-language key-construction vectors.

## License

Code: [Apache-2.0](LICENSE). Data: built from the public sources listed in
[`sources.yaml`](sources.yaml) and [`NOTICE`](NOTICE); each source's terms govern its own
data. `institutions.bin` contains only hashes and type bits — no facility names.