package db

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/XSAM/otelsql"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/getsphericon/sphericon/config"
)

// Pool attribute values of the pool metrics (RegisterPoolMetrics).
const (
	PoolSQL   = "sql"
	PoolRiver = "river"
)

// connMaxIdleTime is how long a pool keeps a connection nothing uses: long enough for the next request of a
// page, and short enough that a burst does not hold its connections for their whole lifetime.
const connMaxIdleTime = time.Minute

// OpenSQLDB opens the application's database/sql pool with the configured connection limits.
func OpenSQLDB(url string, p config.DBPool) (*sql.DB, error) {
	sqlDB, err := openTracedSQLDB(url)
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(p.MaxOpenConns)
	sqlDB.SetMaxIdleConns(p.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(p.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(connMaxIdleTime)
	return sqlDB, nil
}

func openTracedSQLDB(url string) (*sql.DB, error) {
	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.Tracer = newQueryTracer()
	return sql.OpenDB(connector{stdlib.GetConnector(*cfg, stdlib.OptionAfterConnect(keepJSONNumbers))}), nil
}

// keepJSONNumbers has a connection read JSON numbers as they are written. pgx does not send an array
// given as text as that text: database/sql hands river's job args to it as one (riverdatabasesql's
// InsertMany), and pgx decodes the text and encodes it again, which through float64 rounds an id above
// 2^53 or an amount of many digits.
func keepJSONNumbers(_ context.Context, c *pgx.Conn) error {
	codec := &pgtype.JSONBCodec{Marshal: json.Marshal, Unmarshal: UnmarshalNumbers}
	jsonb := &pgtype.Type{Name: "jsonb", OID: pgtype.JSONBOID, Codec: codec}
	c.TypeMap().RegisterType(jsonb)
	c.TypeMap().RegisterType(&pgtype.Type{Name: "_jsonb", OID: pgtype.JSONBArrayOID, Codec: &pgtype.ArrayCodec{ElementType: jsonb}})
	return nil
}

// UnmarshalNumbers is json.Unmarshal with each number of an untyped value kept as a json.Number.
func UnmarshalNumbers(data []byte, v any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	return decoder.Decode(v)
}

// connector is pgx's connector, whose connections tell the pool when they are closed (conn).
type connector struct{ driver.Connector }

func (c connector) Connect(ctx context.Context) (driver.Conn, error) {
	dc, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	pgxConn, ok := dc.(*stdlib.Conn)
	if !ok {
		return nil, errors.Join(fmt.Errorf("db: pgx connected a %T, not its *stdlib.Conn", dc), dc.Close())
	}
	return conn{pgxConn}, nil
}

// conn is pgx's connection with the driver.Validator pgx leaves out. pgx closes the connection of a
// query whose context ends, and database/sql keeps a connection that has no Validator: a request the
// browser gave up on returned its closed connections to the pool, and a request beside it that drew
// one on each of its three attempts failed with "driver: bad connection".
type conn struct{ *stdlib.Conn }

var _ driver.Validator = conn{}

// IsValid reports whether the pool may keep the connection.
func (c conn) IsValid() bool { return !c.Conn.Conn().IsClosed() }

// OpenRiverDB opens the river pool: a database/sql pool of its own, capped at
// SPHERICON_DB_QUEUE_MAX_CONNS, so job workers can never starve the API's pool.
func OpenRiverDB(url string, p config.DBPool) (*sql.DB, error) {
	riverDB, err := openTracedSQLDB(url)
	if err != nil {
		return nil, err
	}
	riverDB.SetMaxOpenConns(p.QueueMaxConns)
	riverDB.SetMaxIdleConns(p.QueueMaxConns)
	riverDB.SetConnMaxLifetime(p.ConnMaxLifetime)
	riverDB.SetConnMaxIdleTime(connMaxIdleTime)
	return riverDB, nil
}

// OpenRiverListener opens the pool river LISTENs on for job notifications. River takes its one
// connection for good (it is never returned), so the pool is capped at one per client. LISTEN
// needs a session of its own: behind PgBouncer the URL must reach Postgres directly or a pool in
// session mode, never transaction mode.
func OpenRiverListener(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.ConnConfig.Tracer = newQueryTracer()
	cfg.MaxConns = 1
	return pgxpool.NewWithConfig(ctx, cfg)
}

// RegisterPoolMetrics exports both pools' statistics through otelsql (the db.sql.connection.*
// metrics) on the global meter provider, so they surface wherever that provider is scraped. The
// pool attribute is their one label of ours, so cardinality is bounded by the number of pools
// (two). Both pools are required. The function it returns unregisters both.
func RegisterPoolMetrics(sqlDB, riverDB *sql.DB) (func() error, error) {
	sqlReg, err := registerOnePool(PoolSQL, sqlDB)
	if err != nil {
		return nil, err
	}
	riverReg, err := registerOnePool(PoolRiver, riverDB)
	if err != nil {
		unregisterErr := sqlReg.Unregister()
		return nil, errors.Join(err, unregisterErr)
	}
	return func() error {
		sqlErr := sqlReg.Unregister()
		riverErr := riverReg.Unregister()
		return errors.Join(sqlErr, riverErr)
	}, nil
}

func registerOnePool(pool string, sqlDB *sql.DB) (metric.Registration, error) {
	reg, err := otelsql.RegisterDBStatsMetrics(sqlDB, otelsql.WithAttributes(attribute.String("pool", pool)))
	if err != nil {
		return nil, fmt.Errorf("register the %s pool metrics: %w", pool, err)
	}
	return reg, nil
}
