# Remindius deployment status

Target: **https://remindius.app** (Cloudflare Workers static assets + routing
worker). Full model and rationale: [`HOSTING.md`](HOSTING.md).

## Current status (2026-07-10)

| Item | Status |
|------|--------|
| Domain set in `landings/astro.config.mjs`, `wrangler.jsonc`, `robots.txt` | ✅ done — `remindius.app` |
| Landing builds locally (`pnpm run build:landing`) | ✅ done — home + `/en/privacy` + sitemap |
| `wrangler deploy --dry-run` validates worker + assets | ✅ passes (10 files, `ASSETS` binding) |
| Combined build (`pnpm build`: landing + Angular app) | ⏳ not run here (needs full workspace `pnpm install` + `nx build remindius-app`) |
| Cloudflare **zone** `remindius.app` active in the Sneat account | ❓ unverified — must exist before a custom-domain deploy |
| Cloudflare **auth** (token / `wrangler login`) | ⛔ **blocked** — no `CLOUDFLARE_API_TOKEN` in env and `wrangler whoami` reports "not authenticated" |
| Deployed | ⛔ not deployed (blocked on the two rows above) |

## Blocker

Deployment cannot be completed autonomously in this environment:

1. **No Cloudflare credentials.** `CLOUDFLARE_API_TOKEN`/`CLOUDFLARE_ACCOUNT_ID`
   are not set, and `wrangler login` is an interactive browser OAuth flow.
2. **Custom-domain attach needs `Zone:DNS:Edit`.** Even with a plain OAuth
   token, attaching `remindius.app` as a Custom Domain requires a DNS-scoped
   token or the dashboard (see [`HOSTING.md` → Token scopes](HOSTING.md#token-scopes--permissions)).

## Manual steps to finish (one-time)

1. **Register/attach the zone.** Ensure `remindius.app` is an **active zone** in
   the Sneat Cloudflare account (domain registered → nameservers at Cloudflare).
2. **Attach the Custom Domain** to the `remindius` worker:
   Workers & Pages → `remindius` worker → **Settings → Domains & Routes → Add →
   Custom Domain** → `remindius.app`. (Cloudflare creates the proxied DNS record
   + TLS cert.)
3. **Deploy** — either:
   - locally: `cd landings && pnpm build && npx wrangler deploy --config wrangler.jsonc`
     (after `wrangler login`, or with a `Workers Scripts:Edit` token), or
   - CI: run the **Deploy landings (Cloudflare)** GitHub Action
     (`.github/workflows/deploy-landings.yml`) after adding repo secrets
     `CLOUDFLARE_API_TOKEN` and `CLOUDFLARE_ACCOUNT_ID`.
4. **Set the GA4 Measurement ID** for `remindius.app` (see README → placeholders)
   — GA is inert until then.

Apex-only is intended (no `www`). If `www → apex` is wanted later, add a zone
Redirect Rule (not a second custom domain) per
[`HOSTING.md`](HOSTING.md#if-you-do-want-www--use-a-zone-redirect-rule-301-to-apex).
