# Agent-path issues

Running log from agent ingest sessions against the real NAS instance (build
`main-8ee7500`). Each entry: where, what happened, suggested fix, size
(S/M/L). Fixed entries are removed; what's left needs a schema change or
new tooling. Newest session first.

## 2026-12-25: first real ingest (folder + Inbox mix, enrich from a brand site)

Setup: a few iPhone HEICs in a local folder, one of them already
uploaded to the Inbox by the owner; the owner also shared an order
confirmation screenshot in chat. The locations already existed,
without codes.

1. **No `packaging` media role.** Observation source `packaging` exists, but
   the matching media role doesn't, so bag-sticker photos use `hang_tag`
   (the playbook now says so, `INGEST_PLAYBOOK.md` §4). *Fix:* add
   `('packaging', 'Packaging', …)` to `media_role`. It needs a migration
   (`migrations/001_init.sql:299` seeds the roles), which bumps
   `schema_version` and so affects export/import compatibility
   (`internal/ingest/import.go:55`): a coordinator decision. **S** (plus
   the migration policy)

2. **No way to point at part of a photo.** One photo can show several items'
   labels (one item's flat lay plus another item's bag sticker). The
   playbook now says to link it to each item with a `caption`, but the
   contract's `Region` type isn't exposed on `BundleMediaRef` or
   observations, so neither the app nor a later agent can find the exact
   spot. *Fix:* optional `region` on bundle media links and observations,
   shown as a crop in the item view. **M**

3. **One receipt for several items is transcribed once per item.** Bundles
   have no shared document, so an order confirmation covering 3 items
   becomes 3 identical `receipt` observations (the playbook now says to do
   this; the false duplicate warnings on the shared `order_number` are
   fixed). *Fix:* a bundle-level `documents[]` (media + observation) that
   items cite by index, or let `observations` reference another item's
   observation by ext_key. **M**

4. **Viewing and cropping photos needs vips.** The playbook (§2) now gives
   the `vips autorot` / `vips crop` commands for the dev container, and the
   server's `display` variant for photos already uploaded. An agent without
   the repo or vips still has no way to get an upright, cropped view of a
   local HEIC before approval. *Fix:* `inv view PHOTO OUT.jpg [--crop
   x,y,w,h]` (vips, autorotated), or a `?crop=` on
   `/media/<sha>/display` for uploaded photos. **M**
