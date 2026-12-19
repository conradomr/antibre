![Antibre](docs/banner.jpg)

# Antibre

> ⚠️ **Under development** — this repository is a work in progress. Structure,
> APIs and features may change at any time.

Monorepo for Antibre apps and services. Each project is independent: its own
dependencies, build, deploy and release cycle.

| Path | What it is | Stack |
| --- | --- | --- |
| `apps/messenger/` | Messaging app | Svelte + Vite + Tailwind |
| `apps/field/` | Field app (in progress) | — |
| `apps/field-app/` | Field app (in progress) | — |
| `services/server/` | API / backend | Go |

Shared code (if needed) lives in `packages/`. Releases are tagged per app,
e.g. `messenger@1.2.0`.
