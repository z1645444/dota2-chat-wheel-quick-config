# Repository Guidelines (`dota2-chat-wheel-quick-config`)

## Overview & Tech Stack

Cross-platform desktop utility (Windows 10+, macOS, Linux) for configuring Dota 2's primary and secondary chat wheels (`chat_wheel_phrase_0..15`).

- **Backend & Shell**: Go (1.24+ / `go.mod`) + Wails v2 (`v2.17.1`)
- **Frontend**: React + TypeScript + Vite (`pnpm`, under `frontend/`)
- **Embedded Data**: `chat-wheel-items.json` (87 standard free phrases) and `recommended-layouts.json` (embedded via `embed.go`)

## Project Layout

- `app.go`, `main.go`, `embed.go`, `linux_env.go`, `wails.json` — Wails desktop shell & bound RPC methods (`frontend/wailsjs/` is auto-generated; do not hand-edit).
- `internal/catalog/` — Embedded phrase catalog & recommended layout loader.
- `internal/vdf/` — Valve KeyValues parser (`Parse`, `ParseLiteral`) and `.vcfg` updater (`UpdateConvars`, `FormatConvars`).
- `internal/steam/` — Cross-platform Steam root, `loginusers.vdf` account, and `libraryfolders.vdf` discovery (`discover_{windows,darwin,linux}.go`).
- `internal/process/` — Dota 2 running process detection (`process_{windows,darwin,linux}.go`).
- `internal/config/` — Convar read/diff/atomic apply, rolling UTC backups, console/`.cfg` export, and user presets.
- `frontend/src/` — React UI, SVG 8-sector `RadialWheel`, `PhrasePicker`, native `<dialog>` modals (`ModalDialog`), `i18n/` (`zh`, `en`, `ru` placeholder), and `styles/` (`tokens.css` + `app.css`).

Keep domain logic in `internal/` decoupled from Wails runtime so it remains unit-testable and cross-compilable (`GOOS=windows` / `GOOS=linux`).

## Domain & Safety Invariants

1. **Radial Slot Mapping**: Slots `0..7` (Wheel 1) and `8..15` (Wheel 2) run **clockwise starting from Right (3:00)**: `0/8=right`, `1/9=lower-right`, `2/10=bottom`, `3/11=lower-left`, `4/12=left`, `5/13=upper-left`, `6/14=top`, `7/15=upper-right`.
2. **Phrase ID `0` Is Valid**: ID `0` is `"Okay."`, never "empty" or "unbound". Wails boundaries must validate `len(phrases) == 16` explicitly via `[]int` + `toSlots` (never use `[16]int` in JSON-bound methods, which zero-pads short arrays).
3. **Config Read/Write Safety**:
   - Target file is `userdata/<accountId>/570/local/cfg/user_convars_0_slot0.vcfg` (falling back to `remote/user_convars.vcfg` when local does not exist yet).
   - Never write `.vcfg` while Dota 2 is running.
   - Always preserve non-wheel convars, sibling VDF blocks (`vdf.UpdateConvars`), unknown/Dota Plus phrase IDs, and case-insensitive convar keys; create a UTC timestamped backup under `appDataDir/backups` (retaining 10 per account) and write via `config.AtomicWrite`.
   - `dotakeys_personal.lst` is read-only and must be parsed with `vdf.ParseLiteral` (Dota 2 writes literal `"\"` for the default Console key without backslash escaping).
4. **Browser/WebView Compatibility**:
   - Theme switching must keep both `<meta name="color-scheme">` and `:root[data-theme]` in sync so older Linux WebKitGTK 4.1 engines without `:has()` or `light-dark()` still work.
   - Modals must use native `<dialog>` (`showModal()`, `dialog[open]` scoped `display`, `overscroll-behavior: contain`, StrictMode `if (dialog.open) return` guard).
5. **Version Alignment**: Keep `wails.json` (`info.productVersion`) and `app.go` (`appVersion`) in sync with `v*` release tags.

## Verification Commands

```bash
# Go formatting, vet, race tests, and cross-OS internal build check
test -z "$(gofmt -l .)"
go vet ./...
go test -race -count=1 ./...
GOOS=windows GOARCH=amd64 go build ./internal/...
GOOS=linux GOARCH=amd64 go build ./internal/...

# Frontend tests, typecheck, and bundle
node --experimental-strip-types --test frontend/src/phrases.test.ts
pnpm --dir frontend exec tsc --noEmit
pnpm --dir frontend run build

# Regenerate Wails bindings & build production app
"$(go env GOPATH)/bin/wails" generate module
"$(go env GOPATH)/bin/wails" build -clean -ldflags "-s -w"
```
