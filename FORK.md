# jdnitrap/flake-management

Fork of [TheOlympusCloud/nixos-manager](https://github.com/TheOlympusCloud/nixos-manager), rebranded as **Flake Management** (Ember Atelier UI).

**Goal:** keep the web GUI; rewrite discovery/writes for a dendritic fleet
(`computers.nix` + `modules/features` + `manager/` write sink).

**First fleet:** `jdnitrap/flakebasic3` branch `dendritic-layout` (same host names).
**Daily flakebasic:** not edited by this product until an explicit cutover.

## Phase 2 (done)

- `NIXMGR_LAYOUT` / `services.nixos-manager.layout`: `auto` | `olympus` | `dendritic`
- Auto-detect: `modules/computers.nix` or `manager/apply.nix` ⇒ dendritic
- Managed paths (dendritic):
  - host → `manager/hosts/<name>/managed.json`
  - shared → `manager/managed.json`
  - fleet module → `manager/fleet/<name>/managed.json`
- `CreateMachine` scaffolds hardware + manager sink + `modules/features/hosts/host-<name>.nix` and returns a `computers.nix` snippet when the host is not registered yet
- `UpdateManagedModule` writes `manager/apply.nix` + `nixos/managed-configs.py` in dendritic mode

## UI (Ember Atelier)

- Copper-on-ink night theme; warm parchment print theme
- Top horizontal brand strip (not Olympus left rail)
- Mark `◇` / kiln glyph instead of the snowflake

## Phase 3 backend (done)

- Feature list/assign: `ListFeatures` / `SetHostFeature` over `modules/features/**/*.nix` + `hostExtras` in `modules/computers.nix` (dendritic only); `GET /api/features`, `POST /api/features/assign`
- Colmena jobs: `POST /api/jobs` kind `colmena` with `action` apply|build and `targets` (host or `@tag`); needs full scope; streams `colmena` CLI (`NIXMGR_COLMENA`)
- Design B mesh-secrets admin API: `NIXMGR_MESH_SECRETS_DIR` / `services.nixos-manager.meshSecretsDir`; list/get/put/delete secrets and tokens under `secrets/common|hosts` and `tokens/`
- DNS-aware checks: `NIXMGR_CHECK_DNS` / `services.nixos-manager.checks.dns` → `$NIXMGR_DATA/resolv.conf` + systemd `BindPaths` over `/etc/resolv.conf` for the service only
- `GET /api/info` includes `layout`, `checkDns`, `meshSecrets`

## Phase 3 UI (done)

- Features view (`#/features`, `g t`), Colmena panel on Deployments, Mesh Secrets panel in Settings

## Phase 4 polish (done)

- Ember Atelier chrome: primary+More nav, breadcrumbs, job chip, keymap `?`, calm surfaces, Fleet AtelierDock
- Features CRUD + computers.nix round-trip tests; CreateMachine writes `hostExtras`
- Colmena apply blocked while comin rolls out; dry-run (`dry-activate`) action
- Mesh secrets: rotate token, reveal TTL, server `audit.log`
- Olympus→dendritic LayoutWizard (plan only, no auto-move)
- Health surfaces `checks.dns` + dns-lock guidance on resolve failures

## Cutover

- Zenbook flakebasic input `nixos-manager` → `github:jdnitrap/flake-management`
- Module/binary still `services.nixos-manager` / `nixos-manager` for drop-in compatibility

## Still optional

- manager/fleet Modules UI parity; Harmonia binary-cache cookbook for dendritic fleets
- Full dendritic e2e (Features → Changes → Colmena build)
- Re-apply discarded demo1 openssh=false if still desired

