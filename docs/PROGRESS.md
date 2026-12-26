# Status and open issues

Update this when something ships or an issue is found or fixed. Keep it
current, not a history: git has the history.

## Status (2026-12-26)

- **MVP built** (PLAN.md): items, media, locations, inbox, packing,
  labels, quick add, agent ingest (`POST /api/ingest/bundle`, `inv ingest`,
  playbooks), export/import, backup, zero-write soak and memory checks, CI
  publishing a multi-arch image to GHCR.
- **Deployed** on a TrueNAS custom app from `:latest` (DEPLOY.md), and in
  real use: the first garments were ingested by an agent session following
  the playbooks.
- Measured budgets (DEPLOY.md §8): idle RSS ~15–25 MB, 48 MP HEIC peak
  ~90 MB (app + vips), zero writes while idle and browsing.

## Next

- Ingest more real items with an agent session (INGEST_PLAYBOOK, then
  ENRICH_PLAYBOOK), dry run first, applied on the owner's yes. Log anything
  awkward for the agent under "Agent path" below.
- Finish the unverified checks in TESTING.md (iPhone, NAS restore, soak and
  memory on the NAS).

## Open issues

Size: S under an hour, M a few hours, L a day or more.

### App

- History shows a past move's destination by its *current* path (after a
  box moves, an old pack reads "→ Unit 1 › B-021"). M
- An item's first staging reads "Restaged from X to Y"; should read
  "Staged for Y". S
- `GET /api/locations/{id}` returns all contents unpaged; try a full box
  before a large migration. M
- Re-applying an old ingest bundle overwrites a title the owner edited
  since (`title` is required in `BundleItem`). M
- New location form: kind buttons use radio roles without arrow-key
  navigation. S
- UI kit lacks `print`, `camera`, `trash` icons. S

### Agent path

- **No `packaging` media role.** The observation source exists; bag-sticker
  photos use `hang_tag` for now. Adding it is the first migration, which
  bumps `schema_version`; `inv import` only accepts exports of the same
  version (`internal/ingest/import.go`). S, plus that decision.
- **No region on bundle media links or observations**, so a photo showing
  two items' labels can only be told apart by `caption`. Expose the
  contract's `Region` and show it as a crop. M
- **One receipt for several items** is transcribed once per item. Add a
  bundle-level `documents[]` that items cite, or let an observation
  reference another item's by `ext_key`. M
- **Viewing and cropping photos needs vips** (the dev container). Add
  `inv view PHOTO OUT.jpg [--crop x,y,w,h]` or `?crop=` on
  `/media/<sha>/display`. M
- Shared identifier schemes (RN, CA, WPL, order number) are a hardcoded
  list in `internal/ingest/util.go`; make it an `identifier_scheme` flag.
  Ingest also keeps local copies of item/media helpers that could be
  exported instead. S–M

### Media and memory

- A large single-image (non-grid) HEIC, or a grid with a crop box, still
  decodes whole; only tiled iPhone grids are measured. M
- HEIC EXIF has no `Orientation` after vips rotates it. S

### CI

- A run takes ~6½ min: the ingest export tests and the seed/ops tests each
  build the full demo seed (~80 photos through vips), Go has no build
  cache in CI, and arm64 is built under QEMU. Seed once or smaller in
  tests (M), cache `GOCACHE` (S), build arm64 on a native arm runner (S–M).
