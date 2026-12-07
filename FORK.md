# jdnitrap/nixos-manager (dendritic fork)

Fork of [TheOlympusCloud/nixos-manager](https://github.com/TheOlympusCloud/nixos-manager).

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

## Still ahead

- Feature browser UI, Colmena button, Design B secrets UI, DNS-aware checks
- Cutover zenbook console package to this fork; merge flakebasic3 `dendritic-layout` → `main`

See session plan and `Documents/nixos-manager-dendritic-fork-idea.md`.
