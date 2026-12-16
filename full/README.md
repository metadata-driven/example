# Ready to ship

Run `go run ./full` from the repository root. [meta.yaml](meta.yaml) defines
two readers and four orders. [main.go](main.go) looks up sets and attributes
by name, so you can edit the configuration and rerun it without generating Go code.

```text
The Travel Bookshop · Ready to ship

🇫🇷 @alice · Alice Martin · France
  #1  Paris on Foot  × 1  ·  18.50 EUR
  • Postage
  • Gift wrap
  Include a birthday card.

🇮🇪 @sam · Sam Doyle · Ireland
  #4  Edinburgh Walks  × 2  ·  25.00 GBP
  • Postage
```

## Why only two orders?

Go selects active readers in country and login order. For each reader,
`user.NewAttrSet("ready_to_ship")` evaluates this query from the YAML.

```yaml
- name: ready_to_ship
  type: set<order>
  domains: shipping
  query: >-
    from(orders) where(user={{id}}) where(status=paid)
    where(services &= postage) order(id)
```

*London by Rail* is still a draft. *Dublin After Dark* is paid, but Sam will
pick it up in the shop. Change its services to `[signed_copy, postage]` and
run again to include it. Try `where(services &= postage, gift_wrap)` for both
services or `where(services |= postage, gift_wrap)` for either one.

## Where to look in the YAML

| Feature | Example |
| --- | --- |
| App settings and presentation | `vars.report_title`, `domains`, profile layout options, user and set titles, country flags |
| Reference data | `country.items` references `currency.items` by name. The reverse query is `currency.countries`. |
| Enums | Shared `language`, model-scoped `user.membership`, inline `order.status` and `order.services` |
| Collections | `favorite_destinations` stores country references, `interests` stores strings, `services` stores enum values. |
| Input and display | `order.user.lookup`, required fields, multiline instructions, timestamps, amount format and currency unit |
| Storage | The activity group lives in memory. An invoice uses file storage. A parcel uses JSON. |
| Indexes and renames | Unique login, compound indexes, a full-text declaration, and the example rename from `readers.nickname` to `users.display_name` |

## Storage and driver support

Opening the app writes the predefined data to `bookshop.json` and
`bookshop-files/` in the working directory. The report then reads it in a
read-only transaction. Use separate paths for your own data. The sample
records have stable IDs and MDD reapplies fields listed in `items[].data` on
each open. Those fields are read-only in application code. Defaults and
automatic timestamps apply to new records created through the model API.

The JSON driver supports the report queries and unique indexes. The
`book_search` declaration illustrates the metadata for a full-text index.
Running full-text search requires a driver with that capability, such as MySQL.
The [canonical configuration](https://github.com/metadata-driven/spec/blob/main/examples/canonical.yaml)
also shows how to declare an external search index. The Go runtime used here
requires the indexed columns in the same source.

The [specification](https://github.com/metadata-driven/spec/blob/main/specification.md#type-expressions)
allows sets of named enum values such as `set<order.status>`. The Go generator
currently supports sets of models. Use `ctx.Meta().Enum("order.status").Items()`
to list the available statuses in this example.
