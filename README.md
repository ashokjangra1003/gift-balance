# Gift Balance

Replay gift card credits and redemptions while rejecting overdrafts.

**Go 1.22+** · Standard library · Ledger invariants

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a reload. To try your own data, send one JSON object to standard input.

```json
{"limit":100,"changes":[50,-20,30]}
```

The result is written to standard output.

```json
[50,30,60]
```

## How it works

Amounts are integer minor units. A positive change loads credit and a negative change redeems it. Every intermediate balance must stay within the card limit, even if later credits would cover an overdraft.

Read [the implementation](balances.go) and [the test cases](balances_test.go) together. The tests also cover exact redemption and a temporary overdraft. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Add event IDs and ignore identical replays.
