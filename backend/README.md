# remindius/backend

The Go backend for the **Remindius** extension — the dalgo persistence layer for
the reminder/responsibility engine. Reminders are stored per-space at:

```
/spaces/{spaceID}/ext/remindius/reminders/{reminderID}
```

Module: `github.com/sneat-co/remindius/backend` (go 1.26). Built on the shared
Sneat platform (`sneat-go-core`, `sneat-core-modules/spaceus`) and
[DALgo](https://dalgo.io), following the same space-module pattern as
`listus/backend` and `contactus/backend`.

## Ownership boundary

`remindius/backend` owns the Remindius HTTP API, DTOs, DAL/DBOs, facade and
application workflows (including the due sweep and neutral notification port).
`sneat-bots/extensions/remindius` owns Telegram presentation and future bot
callbacks/commands. `sneat-go` is limited to executable registration plus
narrow host adapters for channel transport and contact/identity resolution.

The backend does not import another extension implementation. Bot code consumes
only the `notify4remindius` port and bot-framework APIs; it must not access a
Remindius DAL/DBO or import Sneat-Go.

> **Naming note:** the *implementation* backend lives at `<id>/backend`
> (here, `remindius/backend`), matching every other Sneat extension. `ext-<id>`
> is reserved for the thin, public extension-definition/contract repo.

## Layout

```
const4remindius/    ExtensionID = "remindius"
dbo4remindius/      ReminderDbo (the responsibility object), ReminderBrief,
                    RemindiusSpaceDbo, and the lifecycle state machine (status.go)
dal4remindius/      keys/entries, get, and the space-scoped reminder worker
dto4remindius/      request/response DTOs (embed dto4spaceus.SpaceRequest)
facade4remindius/   the only layer that touches dalgo: Create / MarkDone /
                    Snooze / Wake / Decline / Cancel / Delegate / GetReminder
```

## The responsibility object & lifecycle

`ReminderDbo` carries the responsibility (title, description, `assignedTo`,
observers, `dueAt`, priority, `sourceProduct`/`sourceEntityRef`, and an
append-only `history`), plus the standard audit + space/user-ID fields. Its
`status` moves through the state machine specified in
[`backstage/spec/features/remindius/responsibility-core`](https://github.com/sneat-co/backstage/blob/main/spec/features/remindius/responsibility-core/README.md):

```
draft ─▶ active ⇄ snoozed ─▶ completed | declined | cancelled | expired
```

`completed`/`declined`/`cancelled`/`expired` are terminal. Illegal transitions
are rejected (`dbo4remindius.CanTransition`). Every transition appends a
`HistoryEntry` and writes the authoritative record; the denormalised space brief
is kept best-effort in sync.

## Access boundary

All operations run through `dal4spaceus` workers, which enforce that the calling
user is a member of the owning space — a non-member cannot read or write another
space's reminders.

## Develop

```sh
cd backend
go build ./...
go vet ./...
go test ./...
```

## Wired end-to-end ✅

- **HTTP surface** — `api4remindius` exposes `POST /v0/remindius/{create_reminder,
  mark_done,snooze,wake,decline,cancel,delegate}`; `remindiusext.Extension()`
  registers them.
- **sneat-go** — registered in `pkg/sneatmain/sneat_main.go` (module `v0.1.0`);
  server build + registration test green.
- **Frontend** — the app's `ReminderService`
  (`apps/remindius-app/src/app/reminders/`) calls these endpoints via
  `SneatApiService` and reads the live list from Firestore; the page is
  space-scoped (`/space/:spaceType/:spaceID/reminders`).

## Live

- **Deployed** — sneat-go auto-deploys to Cloud Run after Go CI on `main`; the
  registration commit is live and the endpoints serve on `api.sneat.cloud`
  (`POST /v0/remindius/create_reminder` → `401` auth-required, i.e. registered).
- **Firestore reads authorised** — the existing `sneat-firebase` rule
  `match /spaces/{space}/{document=**}` grants `list, read` to space members
  (`isSpaceItemGrantedToUser`), which already covers
  `/spaces/{spaceID}/ext/remindius/reminders`. Client writes go through the API
  (admin SDK), not client Firestore.

## Gentle Nudge & Escalation (in progress)

- **`expired` computation ✅** — `facade4remindius.ExpireIfOverdue` +
  `DueSpec.IsPastDate` transition an overdue active/snoozed reminder to
  `expired` (the "what happens if you do nothing" path). Tested.
- **Nudge builder + delivery port ✅** — `notify4remindius`: `BuildNudge`
  composes a gentle message + Mark done / Snooze inline actions
  (`remind_nudge?reminder=<id>&action=…`); a `MessageSender` port
  (`SetSender`/`Sender`) lets sneat-go wire a real channel adapter. The core
  module stays free of any bot framework. Tested.
- **Extracted bot view ✅** — Telegram inline-keyboard rendering now lives in
  `sneat-bots/extensions/remindius/notify4remindiusview`. Sneat-Go retains only
  channel transport and recipient resolution. The responsible-person → Telegram
  chat linking and Mark done / Snooze callback commands remain product follow-ups.

## Remaining follow-ups

- **DueAt → Calendarius (partial ✅)** — `due` is now a structured `DueSpec`
  (`dbo4remindius/due.go`): `Date`/`Time` validated with the same
  `sneat-go-core/validate` functions Calendarius uses, plus a `HappeningID`
  reference seam and an optional human `Text`. Live (backend v0.1.1). The
  remaining step is the two-way link — creating/binding an actual Calendarius
  happening (event) and surfacing it in the reminder — plus recurrence via
  Calendarius `RepeatPeriod`.
- **Brief sync in dalgo2memory** — transitions write the full record; the
  denormalised space brief is field-path updated (best-effort; ignored in the
  in-memory test adapter).
