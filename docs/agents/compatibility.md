---
description: What the Gateway, Dashboard, MDCB and stored data rely on in Pump, and where a new record field has to go. Read before changing the analytics record, aggregates, serializers, a table or collection, the hybrid pump, an exported name in pumps/, or a setting.
paths: ["analytics/**", "serializer/**", "pumps/hybrid.go", "pumps/mongo*.go", "pumps/sql*.go", "pumps/graph_*.go", "pumps/mcp_*.go", "pumps/common.go", "pumps/pump.go", "config.go", "storage/**", "go.mod"]
---

# Compatibility

Pump, the Gateway, MDCB and the Dashboard are released and upgraded separately. A new Pump reads records from an older Gateway, and an older Pump reads records from a newer one. When a change cannot work both ways, stop and ask.

## Who depends on this repo

- **Gateway** encodes `analytics.AnalyticsRecord` with `serializer/` and adds the serializer's suffix (`GetSuffix`) to the Redis key. Changing a suffix or key name strands records in Redis.
- **MDCB** decodes the JSON the `hybrid` pump sends and writes it with the Mongo, SQL, GraphQL and MCP pumps in `pumps/`. Exported types there, such as `MongoPump`, `SQLPump`, `MongoConf` and `PostgresConfig`, and their `Init` behaviour are a contract.
- **Dashboard** queries the tables and collections, and imports `analytics` for the aggregate types. Its tests also use the pumps.

These three pin a Pump version in `go.mod`. When a change needs them too, the Pump pull request merges first; they then move their pin.

## Adding a field to the record

`AnalyticsRecord` in `analytics/analytics.go` is written in several forms. Check each one:

1. The struct field, with its `json` tag and a `gorm` column name. msgpack uses the Go field name, so renaming the field breaks old records.
2. `analytics/analytics.proto`: the next free number. Never reuse or renumber one. Regenerate `analytics/proto/analytics.pb.go` with the `protoc` and `protoc-gen-go` versions its header names.
3. `serializer/protobuf.go`, in **both** directions. A field missing here is dropped without an error when the Gateway uses protobuf.
4. `GetFieldNames` and `GetLineValues`, in the same order. The CSV pump writes its columns from them, so add at the end.
5. The pumps that build their own document from the record, such as `pumps/elasticsearch.go`, when the field should reach them.
6. A test that an old record still decodes, with the new field empty. `analytics/testdata/` holds fixed old records in each format; do not regenerate them from the current struct.

## Stored data

- SQL tables are changed by GORM's `AutoMigrate` at start-up. With `table_sharding` on, only the current day's table is migrated unless `migrate_sharded_tables` is set, so older daily tables can lack a new column.
- A new column must accept rows that do not have it. Do not rename or drop columns or collections.
- Some stored names differ between formats on purpose. An MCP record's method is `jsonrpcmethod` in MongoDB and `jsonrpc_method` in SQL. Keep them.

## Hybrid pump

`pumps/hybrid.go` calls `PurgeAnalyticsData`, `PurgeAnalyticsDataAggregated` and `PurgeAnalyticsDataMCPAggregated` on MDCB. MDCB can be older than Pump. A new function needs MDCB's side first and a decision on what happens when MDCB does not have it.

## Settings

Every setting is read from `pump.conf` and from a `TYK_PMP_*` variable. Deprecated `PMP_*` variables still work and log a warning; keep them working. A new setting needs a doc comment and a default that leaves existing installations unchanged.
