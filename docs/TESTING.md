# Testing and first-use checklist

Start with a small real batch, then check the NAS before depending on it.
The automated suite already covers much of the backend; phone behavior and
the actual deployment still need hands-on verification.

## 1. Start here: a short local session

The local app was already running at http://localhost:8480 during the
2026-11-01 review. Open that URL on the Mac. If it is stopped, `make up`
builds and starts it. This uses the production Compose volumes, which may
already contain data; do not delete them to reset a test.

- [ ] Open Items, search for an existing item, open it, then go Back.
  The search/filter state should survive. Reload its detail URL to check
  deep links.
- [ ] Open Inbox and upload photos for **3–5 garments**, including a label
  photo, a portrait photo, and a large iPhone photo. Add a context note.
  Previews should finish processing, be upright, and remain readable when
  opened full size. The note should remain after a reload.
- [ ] Upload the exact same file again. It should report a duplicate and
  reuse the stored photo. Picking the same camera-roll photo again can
  produce different bytes on iOS; use an unchanged file for this check.
- [ ] Assign photos to an item or create an item from Inbox. For agent
  transcription/enrichment, use [the ingest playbook](agents/INGEST_PLAYBOOK.md):
  inspect the photos, prepare a bundle, dry-run it, then apply it. Uploading
  alone does not run an agent or transcribe labels automatically.
- [ ] Review the item: correct title/size if needed, compare label text
  against the photo, and accept review. Confirm your edit survives reload.
- [ ] Stage an item for a destination; in Packing, pack it into a test box.
  Search for the item and confirm its box/path. Move the box and confirm
  the item's path follows it. Try Undo on a test move.

Use clearly named test items/boxes for move and undo exercises. Keep the
first real batch small enough to inspect every record.

## 2. Real iPhone session

`localhost` on the phone means the phone itself. Use the Mac's LAN address
on the same Wi-Fi, or the NAS address once deployed. For off-LAN access,
use the NAS's Tailscale address with Tailscale connected on the phone.

- [ ] In Safari, upload from Photos: a normal photo, an HEIC original from
  Files if available, and a large 48 MP original. Check previews,
  orientation, full-size viewing, and per-photo context.
- [ ] Check the stored format/name in the media metadata: Safari may send
  JPEG instead of HEIC. A JPEG success does not verify HEIC decoding.
- [ ] Search, open a photo, close it, edit an item, and pack it using only
  the phone. Check sheets, keyboard overlap, scrolling, and tap targets.
- [ ] If using labels, print one at the intended size and scan it with the
  phone camera. It should open the correct box at an address the phone can
  reach. A QR generated on localhost may contain an unusable phone URL.

## 3. Automated checks (from the repo root)

Docker Desktop must be running. Go need not be installed on the Mac;
these Make targets use the Linux dev container when Go is absent.

```sh
# First setup only, or after dependency changes:
make deps

# Regular checks and production frontend build:
make test
make web

# Fresh Go execution, rather than cached test results:
docker compose -f .devcontainer/docker-compose.yml run --rm -T dev go test -count=1 -v ./...
```

Do not use `-short` for a release check: it skips seed, memory, and soak
coverage. Memory/soak checks also need Linux and the container's image
tools. In verbose output, check for `SKIP` rather than assuming every test
executed.

`make test` includes Go vet, Go tests, Svelte type/accessibility diagnostics,
and Vitest. The six frontend test files exercise helpers/API-client logic
in Node; they do not automate rendered pages, Safari, or a complete browser
workflow. Keep the manual steps above even when the suite is green.

CI additionally checks Go formatting, OpenAPI lint, actionlint, shellcheck,
an amd64 runtime smoke test, and a multi-architecture image build. CI is
**manual only** (`.github/workflows/ci.yml`); pushing does not trigger it.
Running it on main or a version tag publishes an image. Arrange that as a
release step after local acceptance.

## 4. Before relying on the NAS

Follow [DEPLOY.md](DEPLOY.md) for dataset paths, ownership, deployment,
backup, and restore commands.

- [ ] Run manual CI and confirm both image architectures build and the
  amd64 runtime smoke test passes. Confirm the NAS can pull the image.
- [ ] Check `/api/health`: status `ok`, a vips version, and the intended
  image version. Verify the SSD/HDD mounts and permissions.
- [ ] Repeat the small upload → review → pack → find → move-box workflow
  on the NAS, including phone access over Tailscale away from home Wi-Fi.
- [ ] If enabling `INV_TOKEN`, verify writes fail without it and succeed
  with it; verify the UI token prompt and behavior after reload. Reads
  deliberately remain open.
- [ ] Restart the app and verify records, photos, and box placements remain.
- [ ] Create a database backup and rehearse recovery in a **separate test
  instance**, with copied media. Verify items and originals after recovery.
  Also rehearse export/import into an empty test database. Automated backup
  and round-trip tests do not verify your NAS snapshot/restore setup.
- [ ] Run the zero-write soak on the NAS after processing is finished and
  reads have warmed up; leave the app unedited during measurement. See
  DEPLOY.md §8 for the command. Investigate any failure.
- [ ] Confirm memory on the deployed architecture: idle RSS <40 MB and
  app + image-worker peak <150 MB, especially with real large photos.
  `scripts/measure-memory.sh` measures generated fixtures in a separate
  temporary deployment; it does not measure your existing NAS container.

## Known limits to watch

- Large single-image HEICs and grids with a crop box may decode the whole
  image; the synthetic tiled fixture does not establish their memory use.
- Reapplying an old ingest bundle can overwrite a title edited afterward.
  Use a disposable item to check this before adopting repeated enrichment.
- Location detail returns all contents without paging: try a realistically
  full box before a large migration.
- History resolves a past move destination using its current path; first
  staging text can say "Restaged". These are logged polish issues.
- Earlier progress notes reported intermittent soak failures. The latest
  commit isolates the soak from Go's test-log writes; a successful current
  run does not establish long-term stability on the NAS.

## Review results — 2026-11-01 (Mac, Linux arm64 containers)

- Passed `make test`: Go vet/tests, Svelte check (0 errors / 0 warnings),
  81 Vitest tests in six files. That invocation used cached Go results.
- Passed a second, uncached `go test -count=1 -v ./...` run with no skipped
  tests, including the 48 MP HEIC memory test, backup tests, export/import,
  and zero-write soak. The soak recorded zero writes during idle and 444
  browse requests; its control edit registered 61,440 bytes of writes.
- Passed `make web`, Go formatting, OpenAPI lint, actionlint, shellcheck.
- Existing app health: `ok`, schema 1, vips 8.16.1, version `local`.
  Items page rendered existing demo/fixture records in a desktop browser.
- Real phone, real clothing ingest, NAS, recovery rehearsal, and remote CI
  release checks remain unchecked above. Existing app records were not edited.
