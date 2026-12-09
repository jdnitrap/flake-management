# Flake Management

<p align="center">
  <img src="docs/images/intro.gif" width="800" alt="Flake Management Ember Atelier: copper-on-ink banner with ◇ kiln mark and ember glow">
</p>

DO NOT USE THIS REPO.  THIS IS JUST FOR TEST OUT A DENDRITIC FLALE SETUP.  PLEASE USE THE ORIGINAL IDEA FROM, "The Olympus Cloud" Self-hosted web console for a NixOS fleet kept in one git flake. Fork of
[TheOlympusCloud/nixos-manager](https://github.com/TheOlympusCloud/nixos-manager)
with a distinct **Ember Atelier** UI and support for **dendritic** fleets.

The NixOS module and binary remain named `nixos-manager` so an existing host
can cut over by changing the flake input URL.

**Repo:** https://github.com/jdnitrap/flake-management  
**Layout notes:** [FORK.md](FORK.md)

## Screens

Ember Atelier look (copper-on-ink night theme, top strip, `◇` mark) — stylized product art matching the live console chrome:

| Login kiln | Fleet graph |
|---|---|
| ![Login: copper kiln dialog and ember horizon](docs/images/atelier-login.jpg) | ![Fleet: machine graph with copper edges](docs/images/atelier-fleet.jpg) |
| **Features** | **Hero still** |
| ![Features: dendritic feature table and host toggles](docs/images/atelier-features.jpg) | ![Hero: flake·mgmt top strip and kiln](docs/images/atelier-hero.jpg) |

Press `?` in the live UI for the keymap. Theme: Night (default) or Print (parchment) in Settings.

## What this fork adds

- **Ember Atelier UI** — copper-on-ink theme, top navigation strip, `◇` mark
  (not the upstream left-rail Cellwork look).
- **Dendritic layout** — click edits land in `manager/hosts/<name>/managed.json`;
  host features live in `modules/computers.nix` + `modules/features/**/*.nix`.
- **Features view** (`#/features`, `g t`) — browse features and assign them per host.
- **Colmena** — apply/build from Deployments beside everyday comin pull.
- **Design B mesh secrets** — Settings admin for `/var/lib/fleet-secrets` when
  `meshSecretsDir` is set.
- **Check DNS** — `checks.dns` bind-mounts public resolvers inside the service
  only (host dns-lock can stay).

Olympus (upstream starter) layout still works: `hosts/<name>/managed.json`,
`modules/fleet/`, `modules/managed.json`. Set `services.nixos-manager.layout`
to `auto` (default), `olympus`, or `dendritic`.

## Fleet layouts

| Layout | Managed JSON | Shared / fleet modules | Feature menu |
|--------|--------------|------------------------|--------------|
| Olympus | `hosts/<name>/managed.json` | `modules/managed.json`, `modules/fleet/<name>/` | — |
| Dendritic | `manager/hosts/<name>/managed.json` | `manager/managed.json`, `manager/fleet/<name>/` | `computers.nix` + `modules/features/` |

`auto` chooses dendritic when the working copy has `modules/computers.nix` or
`manager/apply.nix`.

## Quick start (NixOS module)

```nix
{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.11";
    flake-management = {
      url = "github:jdnitrap/flake-management";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    { nixpkgs, flake-management, ... }:
    {
      nixosConfigurations.console = nixpkgs.lib.nixosSystem {
        system = "x86_64-linux";
        modules = [
          flake-management.nixosModules.default
          (
            { config, ... }:
            {
              services.nixos-manager = {
                enable = true;
                listen = "0.0.0.0:8080";
                openFirewall = true;
                author = {
                  name = "You";
                  email = "you@example.org";
                };
                passwordHashFile = "/var/lib/secrets/nixos-manager-password";
                remote = "https://github.com/you/fleet.git";
                layout = "auto";
                checks.build = true;
                checks.dns = [
                  "9.9.9.9"
                  "1.1.1.1"
                ];
                # Optional Design B store (same machine as fleet-secrets-sidecar):
                # meshSecretsDir = "/var/lib/fleet-secrets";
              };
              environment.systemPackages = [ config.services.nixos-manager.package ];
            }
          )
        ];
      };
    };
}
```

Password hash (once):

```sh
sudo install -d -m 700 /var/lib/secrets
printf '%s\n' 'YOUR_PASSWORD' | nix run github:jdnitrap/flake-management -- hash-password \
  | sudo tee /var/lib/secrets/nixos-manager-password >/dev/null
sudo chmod 600 /var/lib/secrets/nixos-manager-password
```

The service user is `nixos-manager`, state under `/var/lib/nixos-manager`.
Logs: `journalctl -u nixos-manager`.

## Useful options

| Option / env | Meaning |
|--------------|---------|
| `services.nixos-manager.layout` / `NIXMGR_LAYOUT` | `auto` \| `olympus` \| `dendritic` |
| `services.nixos-manager.checks.build` / `NIXMGR_CHECK_BUILD` | Whether checks build systems on the console |
| `services.nixos-manager.checks.dns` / `NIXMGR_CHECK_DNS` | Public DNS for checks/Colmena inside the service |
| `services.nixos-manager.meshSecretsDir` / `NIXMGR_MESH_SECRETS_DIR` | Design B admin store root |
| `NIXMGR_COLMENA` | Colmena binary (module puts `pkgs.colmena` on `PATH`) |
| `NIXMGR_REMOTE` | Git remote to clone and push |
| `NIXMGR_AUTHOR_NAME` / `NIXMGR_AUTHOR_EMAIL` | Commit identity |

## Deploy loop

1. Edit in the UI (or by hand in the flake).
2. Check → commit → push.
3. Each machine’s [comin](https://github.com/nlewo/comin) pulls and switches.
4. Optional: Colmena **build** / **dry-run** / **apply** from Deployments (drawer). Prefer one path per host; apply is blocked while a comin rollout is live.

### Binary cache (optional)

Enable Harmonia via `services.nixos-manager.cache` (upstream module) on the console host so Colmena/comin clients can substitute store paths instead of rebuilding. Point fleet machines at that cache URL in their Nix settings.

Do not run Colmena apply and a local comin/rebuild switch on the same host at once.

## Development

```sh
cd web && npm ci && npm test && npm run check && npm run build && cd ..
CGO_ENABLED=0 go test ./internal/core/ -short
nix build .#default
```

`npm run dev` in `web/` proxies `/api` to a backend on `127.0.0.1:8080`.

## Attribution

Core product and much of the operational behaviour come from upstream
nixos-manager. This repository’s UI chrome, dendritic write paths, Features /
Colmena / Design B surfaces, and branding are jdnitrap’s Flake Management fork.
