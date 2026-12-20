# The Travel Bookshop

A small [MDD for Go](https://github.com/metadata-driven/mdd) example. Alice lives
in France. She pays for one travel guide in euros and starts a second order in
pounds. The shop keeps the currency of each purchase.

## Run it

With **Go 1.24 or newer**, open the extracted project directory and run

```sh
go run .
```

```text
@alice · France
  #1  Paris on Foot       18.50 EUR   Paid
  #2  London by Rail      12.00 GBP   Draft
```

The generated Go files are included. The first run downloads the Go modules.
Each run starts with a fresh in-memory store.

## Follow the orders

Start with [models/meta.yaml](models/meta.yaml) and [main.go](main.go).

1. **Open the shop.** `models.NewApp()` uses the embedded YAML. The `items`
   under `country` and `currency` supply three countries and two currencies.
   Both France and Ireland reference the same `eur` record.
2. **Create the orders.** `createOrders` finds or creates Alice. The first order
   uses `alice.Country().Currency()` and the second uses `ctx.CurrencyGBP()`.
   Leaving out `SetStatus` gives the second order its `draft` default.
3. **Commit.** [Order.OnCommit](models/order.go) checks that paid orders have a
   currency and a positive amount. A panic in this hook makes `Execute` roll
   back the transaction and return an error.
4. **Read the result.** `printOrders` runs in a new read-only transaction.
   `user.Orders()` runs the query below with the current user's ID. Each order
   stores a single reference to its user.

```yaml
- name: orders
  type: set<order>
  query: 'where(user={{id}}) order(id)'
```

**Try it.** Add `where(status=paid)` before `order(id)` in that query, then run
`go run .` again. Only *Paris on Foot* appears. Both orders still exist.

## Make it yours

- **Keep data between runs.** Change `conn: 'mem:'` to `conn: 'json:./starter.json'`
  in [models/meta.yaml](models/meta.yaml). Run twice and inspect `starter.json`.
  The `IsNew()` check keeps the sample orders from being added twice.
- **Change the Go API.** After adding a field, model, enum value or named item,
  run `go generate ./models` and then `go run .`. The generator updates declarations
  marked `// mdd:generated` and preserves hand-written methods such as `OnCommit`.
- **Start a new project.** Keep `main.go`, `models/`, `go.mod` and `go.sum`.
  If you rename the module, update the import of `models` in `main.go` to match.
  The [full example](full/) is independent and can be left out.

## Explore the full configuration

```sh
go run ./full
```

[The shipping example](full/README.md) uses the same four models with more
metadata. It reads [full/meta.yaml](full/meta.yaml) through the dynamic Go API
and prints the paid orders that need postage.

## Use PostgreSQL

To store shop records in PostgreSQL, add this import in [main.go](main.go).

```go
import _ "github.com/metadata-driven/mdd/driver/postgres"
```

Set the `shop` connection in [models/meta.yaml](models/meta.yaml) to
`postgres://bookshop@localhost:5432/bookshop` and adjust it for your database.
Run `go mod tidy` and then `go run .` to create the tables and indexes.

[Metadata specification](https://github.com/metadata-driven/spec/blob/main/specification.md)
· [Go runtime guide](https://github.com/metadata-driven/mdd/blob/main/docs/runtime.md)
