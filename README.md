![Antibre](docs/banner.jpg)

# <img src="docs/icon.png" width="40" alt="" /> Antibre

> ⚠️ **Under development** — this repository is a work in progress. Structure,
> APIs and features may change at any time.

## Summary

- [What is Antibre?](#what-is-antibre)
- [What are its parts?](#what-are-its-parts)
- [Explanation of the parts](#explanation-of-the-parts)
- [How you can use it](#how-you-can-use-it)
- [FAQ](#faq)
- [Licenses](#licenses)

## What is Antibre?

Antibre is a project that aims to offer libre and high-quality software for the kinds of software most used by Brazilian companies, which pay dearly for unnecessary subscriptions and poor services. 

With Antibre, you can use and
redistribute these programs, and also propose improvements through pull
requests.

## What are its parts?

| Part | Path | What it is | Status |
| --- | --- | --- | --- |
| Messenger | `apps/messenger/` | WhatsApp customer service app for companies | ![in development](https://img.shields.io/badge/in%20development-orange) |
| Server | `services/server/` | Go API and WhatsApp bridge ([whatsmeow](https://github.com/tulir/whatsmeow)) | ![in development](https://img.shields.io/badge/in%20development-orange) |
| Field | `apps/field/` | | ![planned](https://img.shields.io/badge/planned-lightgrey) |
| Field app | `apps/field-app/` | | ![planned](https://img.shields.io/badge/planned-lightgrey) |

## Explanation of the parts

**Messenger** — the WhatsApp customer service app for companies: the inbox
where a team reads and answers what customers send, with folders, labels,
archive and replies. It is built with **Svelte** (JavaScript), **Vite** and
**Tailwind CSS**, and gets all of its data from the server.

**Server** — the backend written in **Go**. It talks to WhatsApp through the
**[whatsmeow](https://github.com/tulir/whatsmeow)** API, keeps the connection, saves conversations and media in
**PostgreSQL**, and serves the API that the messenger uses (it can also serve
the compiled messenger).

**Field software** — planned. The folders are placeholders for now.

## How you can use it

1. Start PostgreSQL.
2. Run the server with `DATABASE_URL` pointing to it. The server creates its
   tables on startup.
3. Open `http://127.0.0.1:8787`, create the first user and pair WhatsApp by QR
   code.
4. To develop the frontend, run `npm run dev` inside `apps/messenger` (it proxies
   `/api` to the server on port 8787).

Everything can run with Podman; the server has a `Containerfile` and the
messenger is built in a Node Alpine container.

## FAQ

### Why this stack?

We use Svelte so we don't have to use React, and JavaScript because we wanted
it to run in browsers: as lightweight as possible, and consistently. If it
weren't for that, we would have done it in Rust.

### Is it safe?

Yes. [whatsmeow](https://github.com/tulir/whatsmeow) has already been solidly tested (it is the engine of the
[mautrix bridge for WhatsApp](https://github.com/mautrix/whatsapp)), and it is used by many people around the world.

### What's the meaning of the dog?

We just like the image. It may change in the future.

## Licenses

- Code: [MIT](LICENSE)
- Banner photo: Elijah Pilchard · Unsplash License
- Chat wallpapers: Kalen Emsley, Matt Hardy, Kendal (@hikendal), Zé Paulo · Unsplash License
