# remindius

Remindius implementation repository. It owns the standalone app and the
host-facing `@sneat/extension-remindius` runtime package.

The public `@sneat/extension-remindius-contract` package is owned and released
by [`ext-remindius`](../ext-remindius). Runtime consumers use providers and
route arrays from the package root; extension libraries use contract tokens.

## Development

```sh
pnpm nx run-many -t lint test build
```

## Funnel channels

Runtime user-flow hand-offs this product takes part in — how it feeds, and is
fed by, the rest of the Sneat ecosystem. Canonical map (all products, chains
and statuses): [backstage `docs/architecture/funnel-map.md`](https://github.com/sneat-co/backstage/blob/main/docs/architecture/funnel-map.md); [the record format](https://github.com/sneat-co/backstage/blob/main/docs/standards/funnel-channels-format.md).

These are **not** spec dependencies — see this product's backstage Idea doc
(`Related Ideas`) for those. Rows are verbatim excerpts of the canonical map;
edit them there, not here.

### Inbound

| ID | Source | Target | Channel | Trigger | Payload | Acquisition role | Status | Evidence |
|---|---|---|---|---|---|---|---|---|
| FC-renewon-remindius-01 | renewon | remindius | renewal-nudge-to-responsibility | User approves a renewal that needs chasing | Reminder/responsibility (`sourceProduct=renewon`) | acquires:remindius — renewer | planned | [`renewon` idea](https://github.com/sneat-co/backstage/blob/main/spec/ideas/renewon.md): renewal, expiry and failed-payment nudges "ride on" Remindius |
| FC-assetus-remindius-01 | assetus | remindius | maintenance-due-to-responsibility | User records an asset service or expiry date | Reminder/responsibility (`sourceProduct=assetus`) | acquires:remindius — owner | planned | [`remindius` idea](https://github.com/sneat-co/backstage/blob/main/spec/ideas/remindius.md): "as a car owner (Assetus), I'm reminded my car service is due"; `assetus` in the `sourceProduct` enum |
| FC-school-portal-remindius-01 | school-portal | remindius | school-task-to-responsibility | School publishes a form or task with a deadline | Reminder/responsibility (`sourceProduct=school-portal`) | acquires:remindius — parent | planned | ADR 0021 §4 graduated bridge ("reminders"); `school-portal` in the `sourceProduct` enum |
| FC-debtus-remindius-01 | debtus | remindius | repayment-nudge-to-responsibility | Lender asks for a debt to be settled | Reminder/responsibility (`sourceProduct=debtus`) | acquires:remindius — borrower | planned | [`remindius` idea](https://github.com/sneat-co/backstage/blob/main/spec/ideas/remindius.md) worked example ("Alex gently reminded you about €25 from dinner"); `debtus` in the `sourceProduct` enum |
