# ClickHouse against Postgres (throwaway, #4619)

Measures the Event and Order tests of a Condition, a Segment's whole count and two reports on both databases, and
compares orders of the ClickHouse tables (ADR 0432). It never reaches `main`. The findings are in the issue and in
the ADR.

| File                         | What it is                                                                                              |
| ---------------------------- | ------------------------------------------------------------------------------------------------------- |
| `sql/01`–`03`, `generate.sh` | One Workspace: 1M Contacts, 20M Events, 800k Orders, 5M Outbound messages, repeatable                   |
| `ddl.go`                     | The ClickHouse tables: six variants of the Events, three of the messages, two of the Movements          |
| `load.go`, `follow.go`       | The load by `(written_xid, id)` below the horizon; 1M Events that get another Contact, in 40 passes     |
| `source.go`                  | The Event set port (`condition.EventSets`) answered by ClickHouse, four ways to read the newest version |
| `reports.go`                 | The email and the revenue report from ClickHouse, compared with the app's figure by figure              |
| `cases.go`, `bench.go`       | The Conditions, the app's own `segments.Preview` measured over both, the answers compared               |
| `corpus_test.go`             | The shared corpus of Conditions (`internal/fixtures/conditioncorpus`) on ClickHouse                     |
| `sql/10_removals.sql`        | The cost of taking rows out                                                                             |

The Postgres side is the app's code: the migrated schema, `segments.Module.Preview`, `analyticsreport.UseCase`.
Outside this folder the branch changes the compiler so that a set may be of the Contacts that fail a test
(`condition/sets.go`), adds `condition/filter_clickhouse.go`, and lets the snapshot transaction write
(`events/snapshot.go`): Postgres refuses a temporary table in a read-only one.

## Run it

On a migrated, empty database of its own (`SPHERICON_DATABASE_URL`) and a ClickHouse at `CH_ADDR`:

```sh
prototypes/clickhouse/generate.sh          # the rows of Postgres
go build -o proto ./prototypes/clickhouse
./proto init && ./proto load                   # the tables and the timed load
./proto copy && ./proto follow                 # the other variants, then the Events that change
./proto check                                  # the same Contacts on both, id by id
./proto segments-pg && ./proto segments-ch     # the whole count
./proto sets -events events_id -read argmax    # the queries of ClickHouse alone
./proto reports-pg && ./proto reports-ch
./proto sql                                    # the query of each case
```

`./proto copies` compares the ways the ids reach Postgres, and `-read`, `-set`, `-copy`, `-full` and `-cold` are described by
`./proto sets -h`. Each case waits for the machine to be idle and writes what was idle beside its result.
