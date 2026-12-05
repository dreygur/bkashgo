# Tests

These hit the bKash tokenized sandbox and only build with the `integration` tag.

```sh
export BKASH_USERNAME=... BKASH_PASSWORD=... BKASH_APP_KEY=... BKASH_APP_SECRET=...
export BKASH_TRX_ID=...   # optional, a live sandbox transaction for TestSearch
go test -tags integration -v ./tests/
```

The v2 suite reads `BKASH_V2_USERNAME`, `BKASH_V2_PASSWORD`, `BKASH_V2_APP_KEY` and `BKASH_V2_APP_SECRET`:

```sh
go test -tags integration -v ./tests/v2/
```

Each package grants one token per run. v2 allows two token calls per hour per app, so run it at most once an hour per credential set.

Without credentials every test skips. In CI they come from repository secrets of the same names, and the sandbox job runs daily or on manual dispatch only.

Executing an agreement needs the payer to approve it at the returned `bkashURL`, so `ExecuteAgreement` and the payment steps after it skip when run unattended.

The public sandbox credentials these tests were written against come from https://github.com/sh0umik/bd-payment-gateway

Hermetic tests that need no network live next to the code in `methods/` and run with plain `go test ./...`.
