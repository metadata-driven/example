# The Travel Bookshop

A small [MDD for Go](https://github.com/metadata-driven/mdd) example. One
[metadata file](models/meta.yaml) defines the bookshop. Go uses the generated
models to create orders and print a shipping list.

## Run it

From the project root, run the example with **Go 1.24 or newer**.

```sh
go run .
```

The generated models are included. The first run downloads Go dependencies
and creates two readers with four orders. No database server is required.

```text
The Travel Bookshop

🇫🇷 @alice · Alice Martin · France
  #1  Paris on Foot       18.50 EUR   Paid · Card
  #2  London by Rail      12.00 GBP   Draft

🇺🇸 @sam · Sam Doyle · United States
  #3  Dublin After Dark   14.00 USD   Paid · Cash
  #4  Edinburgh Walks     25.00 GBP   Paid · Bank transfer

Ready to ship
  #1  Paris on Foot  × 1  ·  Alice Martin, France
    • Postage
    • Gift wrap
    Include a birthday card.
  #4  Edinburgh Walks  × 2  ·  Sam Doyle, United States
    • Postage
```

## Follow one order

[main.go](main.go) opens the app, runs a write transaction and reads the
committed data in a second transaction. All model definitions, business rules
and reporting live in [models/](models/).

1. Start with `user` in [meta.yaml](models/meta.yaml). Follow `user.country`
   to `country` and then `country.currency` to `currency`. The reader’s
   `orders` query leads to `order`, which references `payment_method`.
2. [User.NewOrder](models/user.go) starts with the reader’s preferred language
   and local currency. Both profiles and orders use the same language codes
   (🇬🇧 `EN`, 🇫🇷 `FR`, 🇷🇺 `RU`). Alice prefers French, but her draft order
   for the London guide uses `Enums.Language.EN` and British pounds.
3. [Order.OnCommit](models/order.go) checks that a paid order has a payment
   method, a currency and a positive amount. When the status changes to
   `paid`, it records the reader’s membership, writes an invoice with the
   payment method and saves the invoice’s SHA-256 digest.
4. [Context.PrintReport](models/context.go) calls `user.Orders()` for the order
   history and `user.ReadyToShip()` for the packing list. Both methods come
   from queries on the user model.

## Choose a payment method

The payment group on `order` contains a reference to the `payment_method`
model. Its lookup lists the available methods by title.

```yaml
- name: payment_method
  title: Payment method
  type: payment_method
  lookup: 'from(payment_methods) order(title)'
```

The generator creates a Go method for each predefined record.
[CreateSampleOrders](models/context.go) uses the card record for Alice’s
Paris guide.

```go
order.SetPaymentMethod(ctx.PaymentMethodCard()).
    SetStatus(Enums.Order.Status.Paid)
```

MDD stores the selected record’s ID. Use `order.PaymentMethod().Title()`
to read the label on a paid order. For a draft, check whether
`order.PaymentMethod()` is `nil` first.

## Change the shipping rule

The shipping list includes paid orders with postage. Alice's London order
is still a draft. Sam will pick up the signed Dublin guide at the shop.

```yaml
- name: ready_to_ship
  type: set<order>
  domains: shipping
  query: >-
    from(orders) where(user={{id}}) where(status=paid)
    where(services &= postage) order(id)
```

In [models/meta.yaml](models/meta.yaml), change the last filter to
`where(services &= postage, gift_wrap)` and run `go run .` again.
Only *Paris on Foot* now appears on the shipping list. The order history
still contains all four books.

## Extend the models

After adding a field, model, enum value or named record to the YAML, regenerate
the typed Go API and run the app.

```sh
go generate ./models
go run .
```

[generate.go](models/generate.go) invokes MDD's model generator. It embeds
the YAML in [meta.go](models/meta.go) and updates declarations marked
`// mdd:generated`. Hand-written methods stay in place. If you change the
module path in `go.mod`, update the import of `models` in `main.go` too.

## Storage

| Source | What it stores |
| --- | --- |
| `shop` | Countries, currencies, payment methods, readers and orders in `bookshop.json` |
| `activity` | The reader's online status and last visit in memory |
| `documents` | Invoice files under `bookshop-files/` |

Paths are relative to the working directory. The app adds sample orders only
for newly created readers. Run it again to reuse the data. To start fresh,
move both `bookshop.json` and `bookshop-files/` aside.

The JSON driver enforces unique indexes. PostgreSQL also creates the
`book_search` full-text index. The Redis example requires a separate driver.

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
