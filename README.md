# remindius

Remindius implementation repository. It owns the standalone app and the
host-facing `@sneat/extension-remindius` runtime package.

The public `@sneat/extension-remindius-contract` package is owned and released
by [`ext-remindius`](../ext-remindius). Runtime consumers use providers and
route arrays from the package root; extension libraries use contract tokens.

```sh
pnpm nx run-many -t lint test build
```
