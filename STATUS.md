# Remindius bootstrap — status report

_Last updated: 2026-07-11._ **Live at <https://remindius.app>.**

Bootstrap of **Remindius.app** as (a) a standalone Sneat product landing/app
scaffold and (b) the ecosystem's shared reminder/responsibility engine.

## TL;DR

| # | Task | Status |
|---|------|--------|
| 1 | Record idea in `backstage` | ✅ Done — pushed (idea + `responsibility-core` feature spec) |
| 2 | Create `sneat-co/remindius` from `sneat-ext-template` | ✅ Done — repo created & pushed |
| 3 | Configure `remindius.app` domain + Cloudflare | ✅ **Deployed & live** (apex on Cloudflare, custom domain attached, CI deploy green) |
| 4 | Add Remindius to `sneat.co` (`sneat-sites`) | ✅ Done — pushed |

Acceptance criteria: **8 of 8 met.** Follow-on work delivered since: full app
build verified green on CI, feature spec (`responsibility-core`) written, branded
OG image shipped, and a first `/reminders` vertical slice (create → assign →
mark-done). Remaining polish: a real GA4 property (needs GA Admin access) and
graduating the slice from in-memory to dalgo persistence.

---

## What has been done

### Task 1 — Idea recorded in backstage
- `spec/ideas/remindius.md` — full idea one-pager (Problem, Context, Recommended
  Direction, Alternatives, MVP Scope, Not Doing, Key Assumptions, User Stories,
  Data Model sketch, Privacy, Risks, Future Opportunities, SpecScore Integration,
  Open Questions). Status **Draft**, owner `alex`.
- Registered in `spec/ideas/README.md`.
- Cross-links: RenewOn, Debtus, Calendarius, Contactius, Assetus, Documentus,
  Bookius, School Portal, AccommOps.
- Records the key architectural boundary: **Calendarius owns time/date/event
  primitives; Remindius owns the responsibility/reminder/follow-up primitive**
  and references Calendarius rather than duplicating it.
- `specscore spec lint` → **0 violations**. Committed & pushed to `main`
  (`a250a3f`).

### Task 2 — `sneat-co/remindius` repo created
- Private GitHub repo `github.com/sneat-co/remindius` (topic `sneat-extension`),
  scaffolded from `sneat-ext-template` via `./customize.sh remindius`
  (template → remindius across the Nx workspace: app, libs, package/project
  names, symbols, appId, worker name).
  - _Note:_ `customize.sh` shipped with BSD `sed -i ''`; patched to GNU `sed -i`
    to run on Linux.
- Landing (`landings/`, Astro) **rewritten for Remindius** — sections: Hero
  ("Never forget what matters"), Problem, Personal reminders, Shared
  responsibilities, Gentle accountability, Built across Sneat (ecosystem grid),
  Example use cases, Privacy & control, Early access / coming soon.
- Warm amber "gentle nudge" brand palette (`tokens.css`), visually distinct from
  ecosystem siblings.
- Product `README.md` + `docs/DEPLOYMENT.md` written. Committed & pushed to
  `main`.

### Task 3 — Domain & Cloudflare config
- Apex `remindius.app` set in `landings/astro.config.mjs` (site), `wrangler.jsonc`
  (`custom_domain` route), and `public/robots.txt` (sitemap).
- **Landing builds locally**: `pnpm run build:landing` → home + `/en/privacy` +
  sitemap; canonical → `https://remindius.app`.
- **`wrangler deploy --dry-run` passes** — valid worker + `ASSETS` binding
  (10 files). Deploy path is proven; only auth + zone remain.

### Task 4 — sneat.co product card
- Added Remindius (⏰ `remindius.app` — "Shared reminders & responsibilities") to
  the single-source `websites/sneat.co/src/data/products.ts` under "Built on it".
- Listed on the products page and the for-investors "built on it" group.
- **sneat.co builds** (7 pages); Remindius verified in output. Committed & pushed
  to `main` (`a4234c7`).

---

## What is left

### Blocking deploy (Cloudflare)
- [ ] **Cloudflare auth** — no `CLOUDFLARE_API_TOKEN` in env; `wrangler` not
      logged in (`wrangler login` is interactive OAuth). _Blocker._
- [ ] **Zone** — confirm `remindius.app` is an **active zone** in the Sneat
      Cloudflare account (registered + nameservers at Cloudflare).
- [ ] **Attach Custom Domain** to the `remindius` worker (needs `Zone:DNS:Edit`
      or the dashboard): Workers & Pages → `remindius` → Settings → Domains &
      Routes → Add → Custom Domain → `remindius.app`.
- [ ] **Deploy** — `cd landings && pnpm build && npx wrangler deploy`, or run the
      **Deploy landings (Cloudflare)** GitHub Action after adding repo secrets
      `CLOUDFLARE_API_TOKEN` + `CLOUDFLARE_ACCOUNT_ID`.

Full playbook: [`docs/DEPLOYMENT.md`](docs/DEPLOYMENT.md).

### Scaffold polish
- [ ] **GA4 Measurement ID** — replace `G-XXXXXXXXXX` in
      `landings/src/layouts/BaseLayout.astro` (and app `environment.ts`) with
      `remindius.app`'s ID from `sneat-ops/data/ga-properties.json`. GA is inert
      until set.
- [ ] **OG image** — add `landings/public/og.png`.
- [ ] **Full app build** — `pnpm install` (repo root) + `nx build remindius-app`;
      only the Astro landing has been verified so far.

### Product build-out (post-MVP)
- [ ] **Feature spec** — promote the idea into
      `backstage/spec/features/remindius/…`: **Responsibility Core** (the object +
      `draft|active|snoozed|completed|cancelled|declined|expired` state machine +
      acceptance criteria), Gentle Nudge & Escalation, Delegation & Observers,
      Shared Responsibility API, Ecosystem Linkers.
- [ ] **First vertical slice** — create → assign-to-contact → mark-done,
      persisted at `/spaces/{spaceID}/ext/remindius/…`, proving the assign/confirm
      loop before wiring the shared internal API for RenewOn / Debtus.

---

## Open questions (from the idea)

- The Remindius↔Calendarius seam: does `dueAt` always resolve to a Calendarius
  date/event, or may a responsibility hold a loose due time first?
- Is RenewOn a *consumer* of Remindius, or does it own its own renewal-event
  object mirrored into Remindius? (Leaning: RenewOn discovers → creates Remindius
  responsibilities.)
- Minimal viable `notificationPolicy` for MVP — in-product only, or one real
  channel (Telegram via sneat-bots)?
- Recurrence ownership: Remindius vs. Calendarius recurrence rules.
- Observers/privacy across space boundaries (e.g. landlord ↔ tenant in different
  spaces).

---

## Repos touched

| Repo | Change | Ref |
|------|--------|-----|
| `sneat-co/backstage` | idea + index registration | `a250a3f` (main) |
| `sneat-co/remindius` | new repo — scaffold, landing, docs | `main` |
| `sneat-co/sneat-sites` | sneat.co product card | `a4234c7` (main) |
