![Antibre](docs/banner.jpg)

# <img src="docs/icon.png" width="40" alt="Antibre" /> Antibre

> ⚠️ **Under development** — this repository is a work in progress. Structure,
> APIs and features may change at any time.

Monorepo for Antibre apps and services. Each project is independent: its own
dependencies, build, deploy and release cycle.

| Path | What it is | Stack | Status |
| --- | --- | --- | --- |
| `apps/messenger/` | Messaging app | Svelte + Vite + Tailwind | ![in development](https://img.shields.io/badge/in%20development-orange) |
| `apps/field/` | Field app | — | ![planned](https://img.shields.io/badge/planned-lightgrey) |
| `apps/field-app/` | Field app | — | ![planned](https://img.shields.io/badge/planned-lightgrey) |
| `services/server/` | API / backend | Go | ![in development](https://img.shields.io/badge/in%20development-orange) |

Shared code (if needed) lives in `packages/`. Releases are tagged per app,
e.g. `messenger@1.2.0`.

## Licenses

- Code: [MIT](LICENSE)
- Banner photo: Elijah Pilchard · Unsplash License

