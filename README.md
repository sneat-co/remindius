# remindius

**[Remindius.app](https://remindius.app)** — shared reminders, delegated
responsibilities and gentle follow-ups for families, friends, teams and Sneat
apps.

Remindius turns a reminder into a **responsibility**: an object with a creator, a
responsible person, a due time, a status, observers, an escalation policy and an
audit history — so a reminder can be *assigned, delegated, confirmed and gently
chased* rather than just fired as a notification. It is useful standalone and is
the ecosystem's shared reminder/responsibility engine (RenewOn, Debtus, Assetus,
Documentus, Bookius, School Portal, … build on it).

> **Boundary:** [Calendarius](https://calendarius.app) owns time/date/event
> primitives (when & where). Remindius owns the responsibility/reminder/follow-up
> primitive (who is responsible, is it done, who confirms, how it escalates) and
> *references* Calendarius for time rather than duplicating it.

Product idea & strategy: `backstage/spec/ideas/remindius.md`.

## Outstanding tasks

Bootstrap status (2026-07-10). Done: repo scaffolded from `sneat-ext-template`,
landing rewritten & building, domain wired to `remindius.app`, product card on
sneat.co, idea recorded in backstage.

Remaining:

- [ ] **Deploy to Cloudflare** — blocked: no `CLOUDFLARE_API_TOKEN` and
  `wrangler` is unauthenticated (`wrangler login` is interactive). See
  [`docs/DEPLOYMENT.md`](docs/DEPLOYMENT.md).
- [ ] **Cloudflare zone** — confirm `remindius.app` is an active zone in the
  Sneat Cloudflare account, then attach it as a **Custom Domain** on the
  `remindius` worker (`Zone:DNS:Edit`).
- [ ] **CI secrets** — add `CLOUDFLARE_API_TOKEN` + `CLOUDFLARE_ACCOUNT_ID`
  repository secrets so the **Deploy landings** GitHub Action can run.
- [ ] **Google Analytics** — replace the `G-XXXXXXXXXX` placeholder in
  `landings/src/layouts/BaseLayout.astro` (and the app `environment.ts`) with
  `remindius.app`'s GA4 Measurement ID from `sneat-ops/data/ga-properties.json`.
- [ ] **OG image** — add `landings/public/og.png` (referenced by `BaseLayout.astro`).
- [ ] **Full app build** — run `pnpm install` (repo root) + `nx build remindius-app`;
  only the Astro landing has been verified so far.
- [ ] **Feature spec** — promote the idea into `backstage/spec/features/remindius/…`
  (Responsibility Core: the object + `draft|active|snoozed|completed|cancelled|declined|expired`
  state machine + acceptance criteria).
- [ ] **First vertical slice** — create → assign-to-contact → mark-done,
  persisted at `/spaces/{spaceID}/ext/remindius/…`, before wiring the shared
  internal API for RenewOn / Debtus.

## Repo model

This is the `remindius` product/app/implementation repo, scaffolded from
[`sneat-ext-template`](https://github.com/sneat-co/sneat-ext-template). Per the
Sneat [repo-naming standard](https://github.com/sneat-co/sneat-specs/blob/main/standards/repo-naming.md):

- `remindius` — this product/app repo.
- `ext-remindius` — public extension-definition repo (`typespec/`, `backend/`,
  `frontend/`), created separately if/when cross-repo consumers need the stable
  boundary. The published frontend contract package is
  `@sneat/extension-remindius-contract`.

The local `libs/extensions/remindius/contract` library is a starter public
surface so the app compiles from day one; it graduates to `ext-remindius/frontend`
when needed.

## Stack

- **Nx** workspace (`@nx/angular` 22)
- **Angular 21** + **Ionic 8**, on the shared Sneat platform packages
  (`@sneat/app`, `@sneat/auth-ui`, …)
- **Astro** static landing site (`landings/`) on **Cloudflare** Workers
- **Vitest** unit tests, **Playwright** e2e

## Layout

```
apps/
  remindius-app/        # the Ionic app (composition root)
  remindius-app-e2e/    # Playwright e2e
libs/extensions/remindius/
  contract/             # starter public surface; graduates to ext-remindius/frontend
  internal/             # @sneat/extension-remindius-internal — service impls + provideRemindiusInternal()
  shared/               # @sneat/extension-remindius-shared   — pages/components
landings/               # static Astro marketing site (the public apex) — see docs/HOSTING.md
```

## Develop

```sh
pnpm install
pnpm exec nx serve remindius-app          # app dev server
pnpm exec nx build remindius-app          # production build -> dist/apps/remindius-app/browser
pnpm exec nx run-many -t lint test build
```

### Landing site (`landings/`)

A static **Astro** marketing site that owns the public apex `remindius.app`. The
Angular app mounts at the **root of the same origin**; a Cloudflare Worker
(`landings/worker.js`) routes reserved public paths (`/`, `/{locale}/*`, static
files) to the landing and everything else to the app.

```sh
cd landings
pnpm install
pnpm dev                 # Astro dev server (landing pages only)
pnpm run build:landing   # just the Astro landing  -> landings/dist
pnpm build               # combined build: landing + Angular app -> landings/dist
npx wrangler dev         # preview the REAL landing/app routing locally
```

**Read [`docs/HOSTING.md`](docs/HOSTING.md) before deploying** — custom domain,
apex-only recommendation, `www → apex` redirect, and the exact Cloudflare token
scopes each step needs.

## Deploy (Cloudflare)

The apex `remindius.app` is served by the landing worker as a Cloudflare
**Custom Domain**. Prerequisites and one-time steps are in
[`docs/HOSTING.md`](docs/HOSTING.md); the summary:

1. `remindius.app` must be an **active zone** in the Sneat Cloudflare account.
2. Attach the apex as a **Custom Domain** on the `remindius` worker (dashboard,
   or a `Zone:DNS:Edit`-scoped token — a plain OAuth token cannot create it).
3. `cd landings && pnpm build && npx wrangler deploy --config wrangler.jsonc`,
   or run the **Deploy landings (Cloudflare)** GitHub Action (needs
   `CLOUDFLARE_API_TOKEN` + `CLOUDFLARE_ACCOUNT_ID` repository secrets).

### Post-scaffold placeholders still to set

- **Google Analytics** — replace `G-XXXXXXXXXX` in
  `landings/src/layouts/BaseLayout.astro` with `remindius.app`'s GA4 Measurement
  ID (look up / add in
  [`sneat-ops/data/ga-properties.json`](https://github.com/sneat-co/sneat-ops/blob/main/data/ga-properties.json)).
  Until then GA is inert. Use the same ID in the app's `environment.ts`.
- **OG image** — add `landings/public/og.png` (referenced by `BaseLayout.astro`).

## Standards

Build against the shared platform standards:

- **[Sneat extension standards](https://github.com/sneat-co/sneat-libs/blob/main/docs/extension-standards/README.md)**
- **[Frontend UX standards](https://github.com/sneat-co/sneat-specs/blob/main/standards/frontend-ux/README.md)**
  and the **[screen-flow checklist](https://github.com/sneat-co/sneat-specs/blob/main/standards/frontend-ux/flows.md)**

Dependency updates are managed by Renovate (`.github/renovate.json`).
