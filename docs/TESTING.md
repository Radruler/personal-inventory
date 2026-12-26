# Testing

## Automated (from the repo root)

Docker must be running; Go and Node run in the dev container.

```sh
make deps     # first setup, or after dependency changes
make test     # go vet, go test ./..., svelte-check, vitest
make web      # production SPA build
# uncached Go run, e.g. before a release:
docker compose -f .devcontainer/docker-compose.yml run --rm -T dev go test -count=1 -v ./...
```

`go test` covers the API against a real temp SQLite and real vips,
including the 48 MP HEIC memory test, backup, export/import round trip and
the zero-write soak (these need Linux and vips; `-short` skips them, so
don't use it for a release check, and look for `SKIP` in verbose output).
The vitest suites test helpers and the API client in Node; no test drives
rendered pages or Safari.

CI (`.github/workflows/ci.yml`, **manual only**: Actions → ci → Run
workflow, or `gh workflow run ci.yml --ref main`) also checks gofmt,
OpenAPI lint, actionlint, shellcheck, an amd64 smoke test and the
amd64 + arm64 build. A run on `main` publishes `:latest` and `:sha-<commit>`.

## Manual checks still open

Use clearly named test items and boxes for move and undo checks.

**iPhone** (Safari, over the LAN or Tailscale):

- [ ] Upload from Photos: a normal photo, an HEIC original from Files and
  a 48 MP original. Check previews, orientation, full-size view and
  per-photo context. Check the stored format in the media metadata:
  Safari may send JPEG, which doesn't prove HEIC decoding.
- [ ] Search, open and close a photo, edit an item and pack it using only
  the phone: sheets, keyboard overlap, scrolling, tap targets.
- [ ] Print a box label at its intended size and scan the QR code with
  the phone camera: it must open the box at an address the phone can
  reach (a label printed from `localhost` won't).

**NAS** (DEPLOY.md):

- [ ] With `INV_TOKEN` set: writes fail without it and work with it; the
  UI token prompt survives a reload. Reads stay open by design.
- [ ] Restart the app: records, photos and placements remain.
- [ ] Rehearse recovery in a separate test instance: restore an
  `inv backup` copy with copied media, and import an export into an empty
  database. Check items and originals.
- [ ] Run the zero-write soak on the NAS after processing has finished
  (DEPLOY.md §8), and check idle RSS < 40 MB and app + vips peak < 150 MB
  with real large photos.
